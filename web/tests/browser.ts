import assert from 'node:assert/strict';
import { spawn, type ChildProcess } from 'node:child_process';
import { mkdtemp, rm, writeFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { setTimeout as pause } from 'node:timers/promises';

const origin = process.env.LOGSEQ_TEST_ORIGIN!;
assert.ok(origin, 'LOGSEQ_TEST_ORIGIN is required');
const chrome = process.env.CHROME_BIN || '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome';
const pluginBase = process.env.LOGSEQ_TEST_PLUGIN_BASE;
const profiles: string[] = [];
const children: ChildProcess[] = [];

async function eventually<T>(read: () => Promise<T>, description: string, timeout = 60_000): Promise<T> {
  const deadline = Date.now() + timeout;
  let last: unknown;
  while (Date.now() < deadline) {
    try { const result = await read(); if (result) return result; } catch (error) { if (String(error).includes("SyntaxError")) throw error; last = error; }
    await pause(150);
  }
  throw new Error(`Timed out: ${description}${last ? ': ' + last : ''}`);
}

async function browser() {
  const directory = await mkdtemp(join(tmpdir(), 'logseq-browser-'));
  profiles.push(directory);
  const child = spawn(chrome, ['--headless=new', '--no-sandbox', '--no-proxy-server', '--ignore-certificate-errors',
    '--disable-dev-shm-usage', '--lang=en-US', '--accept-lang=en-US', '--remote-debugging-port=0', `--user-data-dir=${directory}`, 'about:blank']);
  children.push(child);
  let stderr = '';
  child.stderr!.on('data', data => { stderr += String(data); });
  const endpoint = await eventually(async () => stderr.match(/DevTools listening on (ws:\/\/[^\s]+)/)?.[1], 'Chrome startup');
  const socket = new WebSocket(endpoint);
  await new Promise<void>((resolve, reject) => { socket.onopen = () => resolve(); socket.onerror = reject; });
  let sequence = 0;
  let closed = false;
  const pending = new Map<number, { resolve: (value: any) => void; reject: (error: Error) => void }>();
  const diagnostics: unknown[] = [];
  const errors: unknown[] = [];
  socket.onmessage = event => {
    const message = JSON.parse(String(event.data));
    if (message.id) {
      const request = pending.get(message.id); pending.delete(message.id);
      if (message.error) request?.reject(new Error(JSON.stringify(message.error))); else request?.resolve(message.result);
    } else if (message.method === 'Runtime.exceptionThrown' || (message.method === 'Runtime.consoleAPICalled' && message.params.type === 'error')) {
      errors.push(message.params);
    } else if (message.method === 'Log.entryAdded') {
      diagnostics.push(message.params);
    }
  };
  const call = (method: string, params: object = {}, sessionId?: string): Promise<any> => new Promise((resolve, reject) => {
    if (socket.readyState !== WebSocket.OPEN) { reject(new Error('Browser connection closed')); return; }
    const id = ++sequence;
    const timeout = setTimeout(() => { pending.delete(id); reject(new Error(`CDP timeout: ${method}`)); }, 45_000);
    pending.set(id, { resolve: value => { clearTimeout(timeout); resolve(value); }, reject: error => { clearTimeout(timeout); reject(error); } });
    socket.send(JSON.stringify({ id, method, params, sessionId }));
  });
  const target = await call('Target.createTarget', { url: 'about:blank' });
  const attached = await call('Target.attachToTarget', { targetId: target.targetId, flatten: true });
  const send = (method: string, params: object = {}) => call(method, params, attached.sessionId);
  await send('Page.enable'); await send('Runtime.enable'); await send('Log.enable');
  await send('Page.addScriptToEvaluateOnNewDocument', { source: `
    window.__fixtureMessages = [];
    window.addEventListener('message', event => { if (event.data?.selfhostFixture) window.__fixtureMessages.push(event.data); });
    Object.defineProperty(window, 'logseqSelfhostMount', { configurable: true,
      set(mount) { this.__mount = api => { window.__graphAPI = api; return mount(api); }; },
      get() { return this.__mount; }
    });
  ` });
  const evaluate = async (expression: string): Promise<any> => {
    const result = await send('Runtime.evaluate', { expression, awaitPromise: true, returnByValue: true, userGesture: true });
    if (result.exceptionDetails) throw new Error(result.exceptionDetails.exception?.description || result.exceptionDetails.text);
    return result.result?.value;
  };
  const navigate = (url: string) => send('Page.navigate', { url });
  const click = async (selector: string) => {
    await eventually(() => evaluate(`!!document.querySelector(${JSON.stringify(selector)})`), selector);
    await evaluate(`document.querySelector(${JSON.stringify(selector)}).click()`);
  };
  const dump = async () => {
    const snapshot = await evaluate(`({url:location.pathname, text:document.body.innerText.slice(-12000)})`).catch(String);
    console.error(JSON.stringify({ snapshot, errors: errors.slice(-12), diagnostics: diagnostics.slice(-12) }, null, 2));
    const screenshot = await send('Page.captureScreenshot').catch(() => undefined);
    if (screenshot?.data) {
      const path = join(tmpdir(), 'logseq-browser-failure.png'); await writeFile(path, Buffer.from(screenshot.data, 'base64'));
      console.error(`Screenshot: ${path}`);
    }
  };
  const close = async () => {
    if (closed) return;
    closed = true;
    await call('Browser.close').catch(() => undefined); socket.close();
    if (child.exitCode === null) await new Promise<void>(resolve => { child.once('exit', () => resolve()); });
  };
  return { evaluate, navigate, click, dump, close };
}

async function createGraph(page: Awaited<ReturnType<typeof browser>>, name: string) {
  await waitPage(page, `!!document.querySelector('input[name="graph-name"]')`, 'graph name dialog');
  await page.evaluate(`document.querySelector('input[name="graph-name"]').value=${JSON.stringify(name)}`);
  await page.click('[data-testid="create-graph"]');
  await waitPage(page, `!document.querySelector('dialog[data-selfhost-dialog]') && !!window.__graphAPI`, `create ${name}`);
  const graphs = await page.evaluate('window.__graphAPI.list()');
  assert.ok(graphs.some((graph: any) => graph.name === name), `server list includes ${name}: ${JSON.stringify(graphs)}`);
}

async function waitPage(page: Awaited<ReturnType<typeof browser>>, condition: string, description: string) {
  return eventually(async () => {
    await page.evaluate(`(() => {
      const modal = document.querySelector('.e2ee-password-modal-content');
      if (!modal) return;
      for (const input of modal.querySelectorAll('input[type="password"]')) {
        if (input.value) continue;
        Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value').set.call(input, 'Disposable-test-password-42!');
        input.dispatchEvent(new Event('input', {bubbles:true}));
      }
      const submit = modal.querySelector('button[type="submit"]') || [...modal.querySelectorAll('button')].at(-1);
      if (submit && !submit.disabled) submit.click();
    })()`);
    return page.evaluate(condition);
  }, description);
}

let active: Awaited<ReturnType<typeof browser>> | undefined;
try {
  active = await browser();
  await active.navigate(origin);
  await createGraph(active, 'Work');
  console.log('Created encrypted Work graph');
  await active.evaluate(`[...document.querySelectorAll('#selfhost-toolbar button')].find(x => x.textContent === '+ New graph').click()`);
  await createGraph(active, 'Personal notes');
  await active.evaluate(`[...document.querySelectorAll('#selfhost-toolbar button')].find(x => x.textContent === 'Graphs').click()`);
  await eventually(() => active!.evaluate(`[...document.querySelectorAll('dialog button')].some(x => x.textContent === 'Work')`), 'graph picker');
  await active.evaluate(`[...document.querySelectorAll('dialog button')].find(x => x.textContent === 'Work').click()`);
  await eventually(async () => (await active!.evaluate('window.__graphAPI.list()')).some((graph: any) => graph.name === 'Work' && graph.current), 'switch to Work');
  console.log('Created second named graph and switched back');
  const synchronized = await eventually(() => active!.evaluate(`(() => {
    const state=window.logseq.api.get_state_from_store('rtc/state');
    return state?.rtcLock && state.unpushedBlockUpdateCount === 0 && state.localTx === state.remoteTx ? state : null;
  })()`), 'sync connection ready before editing');
  const previousTx = synchronized.localTx;
  await active.evaluate(`(async () => {
    const page = await window.logseq.api.create_page('Server persistence check', {}, {redirect:false});
    await window.logseq.api.insert_block(page.uuid, 'This note survived a fresh browser.', {});
  })()`);
  await eventually(() => active!.evaluate(`(() => {
    const state=window.logseq.api.get_state_from_store('rtc/state');
    return state?.rtcLock && state.unpushedBlockUpdateCount === 0 && state.localTx > ${JSON.stringify(previousTx)} && state.localTx === state.remoteTx;
  })()`), 'server acknowledged note changes');

  if (pluginBase) {
    await active.evaluate(`(async () => {
      const url=${JSON.stringify(pluginBase)};
      const webPkg=await (await fetch(url+'/package.json')).json();
      webPkg.installedFromUserWebUrl=url;
      await LSPluginCore.register({key:'selfhost-persistence-fixture',url,webPkg});
      await window.logseq.api.save_installed_web_plugin(LSPluginCore.ensurePlugin('selfhost-persistence-fixture').toJSON(false));
    })()`);
    await eventually(() => active!.evaluate('window.__fixtureMessages.some(x => x.answer === 7)'), 'plugin initial startup');
    await active.evaluate(`window.logseqSelfhostPlugins.saveSettings('selfhost-persistence-fixture', {answer:42})`);
    await active.evaluate(`window.logseqSelfhostPlugins.storageWrite('selfhost-persistence-fixture', 'kept.txt', 'server-side value')`);
    console.log('Installed plugin and saved settings and user file');
  }

  await active.navigate(origin + '/selfhost/logout');
  await active.click('form button');
  await eventually(() => active!.evaluate(`document.body.innerText.includes('You have signed out of Logseq')`), 'logout');
  await active.close();
  active = await browser();
  await active.navigate(origin);
  await waitPage(active, `[...document.querySelectorAll('dialog button')].some(x => x.textContent === 'Work')`, 'restore graph list on fresh browser');
  await active.evaluate(`[...document.querySelectorAll('dialog button')].find(x => x.textContent === 'Work').click()`);
  await waitPage(active, '!!window.__graphAPI', 'open encrypted graph on fresh browser');
  await eventually(async () => (await active!.evaluate('window.__graphAPI.list()')).some((graph: any) => graph.name === 'Work' && graph.current), 'finish reopening encrypted Work');
  const restored = await active.evaluate('window.__graphAPI.list()');
  assert.deepEqual(restored.map((graph: any) => graph.name).sort(), ['Work', 'Personal notes'].sort());
  assert.ok(restored.some((graph: any) => graph.name === 'Work' && graph.current));
  await eventually(async () => {
    const tree = await active!.evaluate(`window.logseq.api.get_page_blocks_tree('Server persistence check')`);
    return JSON.stringify(tree).includes('This note survived a fresh browser.');
  }, 'restore note content from encrypted server graph');
  if (pluginBase) {
    await eventually(() => active!.evaluate('window.__fixtureMessages.some(x => x.answer === 42)'), 'restore installed plugin and settings');
    assert.equal(await active.evaluate(`window.logseqSelfhostPlugins.storageRead('selfhost-persistence-fixture', 'kept.txt')`), 'server-side value');
    console.log('Fresh browser restored installed plugin, settings, and user file');
  }
  console.log('Fresh browser restored both named graphs and opened encrypted Work graph');
} catch (error) {
  if (process.env.GITHUB_ACTIONS) {
    const message = String(error).replaceAll('%', '%25').replaceAll('\r', '%0D').replaceAll('\n', '%0A');
    console.error(`::error title=Browser workflow::${message}`);
  }
  await active?.dump(); throw error;
} finally {
  await active?.close().catch(() => undefined);
  for (const child of children) if (child.exitCode === null) child.kill();
  for (const directory of profiles) await rm(directory, { recursive: true, force: true, maxRetries: 5, retryDelay: 100 });
}
