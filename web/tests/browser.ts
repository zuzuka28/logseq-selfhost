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

async function browser(reuseDirectory?: string) {
  const directory = reuseDirectory || await mkdtemp(join(tmpdir(), 'logseq-browser-'));
  if (!profiles.includes(directory)) profiles.push(directory);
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
  const type = async (selector: string, value: string) => {
    await evaluate(`(() => {
      const element = document.querySelector(${JSON.stringify(selector)});
      element.focus(); element.select();
    })()`);
    await send('Input.insertText', {text:value});
  };
  const dump = async () => {
    const snapshot = await evaluate(`(async () => ({
      url:location.href, text:document.body.innerText.slice(-12000),
      settings: await window.logseq?.api?.load_plugin_user_settings('selfhost-persistence-fixture'),
      input: document.querySelector('[data-key="answer"] input')?.value,
      profile: await fetch('/selfhost/profile-sync/pull?cursor=0&limit=500').then(r=>r.json()).catch(String)
    }))()`).catch(String);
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
  const offline = async (value: boolean) => {
    await evaluate(`fetch('/__test/profile-network?offline=${value}', {method:'POST'}).then(response => {
      if (!response.ok) throw new Error('Could not change test transport availability');
    })`);
  };
  return { evaluate, navigate, click, type, dump, close, offline, directory };
}

async function graphList(page: Awaited<ReturnType<typeof browser>>) {
  await waitPage(page, `(() => {
    if (location.hash !== '#/graphs') location.hash='/graphs';
    return !!document.querySelector('#graphs');
  })()`, 'native All graphs page');
}

async function createGraph(page: Awaited<ReturnType<typeof browser>>, name: string) {
  await graphList(page);
  await page.click('#graphs .content button');
  await waitPage(page, `!!document.querySelector('.new-graph input')`, 'native graph form');
  await page.evaluate(`document.querySelector('.new-graph input').value=${JSON.stringify(name)}`);
  await page.click('.new-graph > button');
  await waitPage(page, `!document.querySelector('.new-graph') && window.logseq.api.get_state_from_store('git/current-repo') === ${JSON.stringify('logseq_db_' + name)}`, `create ${name}`);
}

async function openGraph(page: Awaited<ReturnType<typeof browser>>, name: string) {
  await graphList(page);
  await page.click(`[data-testid="logseq_db_${name}"] a`);
  await waitPage(page, `window.logseq.api.get_state_from_store('git/current-repo') === ${JSON.stringify('logseq_db_' + name)} && !window.logseq.api.get_state_from_store('db/restoring?')`, `open ${name}`);
}

async function input(page: Awaited<ReturnType<typeof browser>>, selector: string, value: string) {
  await page.type(selector, value);
}

async function installPlugin(page: Awaited<ReturnType<typeof browser>>, base: string) {
  await page.evaluate(`window.logseq.api.set_state_from_store('ui/developer-mode?', true)`);
  await page.click('.toolbar-dots-btn');
  await eventually(() => page.evaluate(`(() => {
    const item = [...document.querySelectorAll('[role="menuitem"], a, button')].find(x => x.textContent.trim() === 'Plugins');
    if (!item) return false; item.click(); return true;
  })()`), 'native Plugins menu');
  await page.click('.cp__plugins-page .more-do');
  await eventually(() => page.evaluate(`(() => {
    const item = [...document.querySelectorAll('[role="menuitem"], a, button')].find(x => /load.*web.*url/i.test(x.textContent));
    if (!item) return false; item.click(); return true;
  })()`), 'native web plugin installer');
  await eventually(() => page.evaluate(`!!document.querySelector('input[placeholder="http://"]')`), 'plugin URL input');
  await input(page, 'input[placeholder="http://"]', base);
  await page.evaluate(`[...document.querySelector('input[placeholder="http://"]').closest('[role="dialog"]').querySelectorAll('button')].find(x => x.textContent.trim() === 'Install').click()`);
  await eventually(() => page.evaluate('window.__fixtureMessages.some(x => x.answer === 7)'), 'plugin initial startup');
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

const fixtureID = 'selfhost-persistence-fixture';
async function settings(page: Awaited<ReturnType<typeof browser>>) {
  return page.evaluate(`window.logseq.api.load_plugin_user_settings(${JSON.stringify(fixtureID)}).then(value=>value[1])`);
}
async function saveSettings(page: Awaited<ReturnType<typeof browser>>, value: object) {
  await page.evaluate(`window.logseq.api.save_plugin_user_settings(${JSON.stringify(fixtureID)}, ${JSON.stringify({disabled:false, ...value})})`);
}
async function serverAnswer(page: Awaited<ReturnType<typeof browser>>, answer: number) {
  return page.evaluate(`(async () => {
    const page = await (await fetch('/selfhost/profile-sync/pull?cursor=0&limit=500')).json();
    return Number(page.changes.filter(x=>x.category === 'settings' && x.key === btoa(${JSON.stringify(fixtureID)}).replace(/=+$/, '')).at(-1)?.data?.answer) === ${answer};
  })()`);
}

let active: Awaited<ReturnType<typeof browser>> | undefined;
let peer: Awaited<ReturnType<typeof browser>> | undefined;
try {
  active = await browser();
  await active.navigate(origin);
  await waitPage(active, `window.logseq?.api?.get_state_from_store('git/current-repo') === 'logseq_db_Demo'`, 'automatic encrypted Demo graph');
  assert.equal(await active.evaluate(`!!document.querySelector('#selfhost-toolbar, dialog[data-selfhost-dialog]')`), false);
  await createGraph(active, 'Work');
  await createGraph(active, 'Personal notes');
  await openGraph(active, 'Work');
  console.log('Created Demo and two named graphs through the native interface');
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
    await installPlugin(active, pluginBase);
    await active.evaluate(`document.querySelector('.cp__plugins-item-card .ctl .de li').click()`);
    await eventually(() => active!.evaluate(`!!document.querySelector('[data-key="answer"] input')`), 'native plugin settings');
    await input(active, '[data-key="answer"] input', '42');
    await eventually(() => active!.evaluate(`(async () => {
      const [,settings] = await window.logseq.api.load_plugin_user_settings('selfhost-persistence-fixture');
      return Number(settings.answer) === 42;
    })()`), 'local settings persisted');
    await active.evaluate(`window.logseq.api.write_plugin_storage_file('selfhost-persistence-fixture', 'kept.txt', 'server-side value', false)`);
    await active.evaluate(`window.logseq.api.write_plugin_storage_file('selfhost-persistence-fixture', 'binary.bin', new Uint8Array([0,127,255]), false)`);
    await eventually(() => active!.evaluate(`(async () => {
      const page = await (await fetch('/selfhost/profile-sync/pull?cursor=0&limit=500')).json();
      return page.changes.some(change => change.category === 'installed' && !change.deleted)
        && page.changes.some(change => change.category === 'settings' && Number(change.data?.answer) === 42)
        && page.changes.some(change => change.category === 'storage' && change.data?.data === 'server-side value');
    })()`), 'server acknowledged profile settings and file');
    console.log('Installed plugin through native UI and synchronized settings and user file');

    peer = await browser();
    await peer.navigate(origin);
    await waitPage(peer, `!!document.querySelector('#graphs')`, 'native server graph list on second device');
    await openGraph(peer, 'Work');
    await eventually(() => peer!.evaluate('window.__fixtureMessages.some(x => Number(x.answer) === 42)'), 'plugin restored on second device');

    await active.offline(true);
    await saveSettings(active, {answer:55});
    assert.equal(Number((await settings(active)).answer), 55);
    await pause(3500);
    assert.equal(await serverAnswer(peer, 42), true, 'offline changes have not reached the server');
    const directory = active.directory;
    await active.close();
    active = await browser(directory);
    await active.navigate(origin);
    await waitPage(active, `!!window.logseq?.api`, 'reopen cached profile');
    await active.offline(false);
    await eventually(() => serverAnswer(active!, 55), 'recover durable queue after browser restart');
    await eventually(() => peer!.evaluate(`Number(window.LSPluginCore.ensurePlugin(${JSON.stringify(fixtureID)}).settings.toJSON().answer) === 55`), 'apply remote settings to running plugin');
    console.log('Recovered offline settings after browser restart and updated the second device');

    await active.offline(true);
    await saveSettings(active, {answer:55, localField:true});
    await saveSettings(peer, {answer:55, remoteField:true});
    await eventually(async () => (await settings(peer!)).remoteField, 'remote field saved');
    await eventually(() => peer!.evaluate(`fetch('/selfhost/profile-sync/pull?cursor=0&limit=500').then(r=>r.json()).then(p=>p.changes.some(x=>x.data?.remoteField))`), 'remote field acknowledged');
    await active.offline(false);
    await eventually(async () => {
      const value = await settings(peer!);
      return value.localField && value.remoteField;
    }, 'merge independent offline edits');

    await active.offline(true);
    await saveSettings(active, {answer:66, localField:true, remoteField:true});
    await saveSettings(peer, {answer:67, localField:true, remoteField:true});
    await eventually(() => serverAnswer(peer!, 67), 'conflicting remote change acknowledged');
    await active.offline(false);
    await eventually(() => active!.evaluate(`document.body.innerText.includes('Both versions are retained locally')`), 'retain and report overlapping conflict');
    assert.equal(Number((await settings(active)).answer), 66);
    assert.equal(await serverAnswer(peer, 67), true);
    await saveSettings(active, {answer:68, localField:true, remoteField:true});
    await eventually(() => serverAnswer(active!, 68), 'explicit edit resolves conflict');
    await eventually(async () => Number((await settings(peer!)).answer) === 68, 'resolved settings reach second device');
    await peer.close(); peer = undefined;
    console.log('Merged independent edits and resolved a retained conflict explicitly');
  }

  await active.navigate(origin + '/selfhost/logout');
  await active.click('form button');
  await eventually(() => active!.evaluate(`document.body.innerText.includes('You have signed out of Logseq')`), 'logout');
  await active.close();
  active = await browser();
  await active.navigate(origin);
  await waitPage(active, `!!document.querySelector('#graphs')`, 'native server graph list on fresh browser');
  await openGraph(active, 'Work');
  const restored = await active.evaluate(`(async () => (await (await fetch('/graphs')).json()).graphs)()`);
  assert.deepEqual(restored.map((graph: any) => graph['graph-name']).sort(), ['Demo', 'Work', 'Personal notes'].sort());
  await eventually(async () => {
    const tree = await active!.evaluate(`window.logseq.api.get_page_blocks_tree('Server persistence check')`);
    return JSON.stringify(tree).includes('This note survived a fresh browser.');
  }, 'restore note content from encrypted server graph');
  if (pluginBase) {
    await eventually(() => active!.evaluate('window.__fixtureMessages.some(x => Number(x.answer) === 68)'), 'restore installed plugin and settings');
    assert.equal(await active.evaluate(`window.logseq.api.read_plugin_storage_file('selfhost-persistence-fixture', 'kept.txt', false)`), 'server-side value');
    assert.deepEqual(await active.evaluate(`window.logseq.api.read_plugin_storage_file('selfhost-persistence-fixture', 'binary.bin', false).then(value=>Array.from(value))`), [0,127,255]);
    console.log('Fresh browser restored installed plugin, settings, and user file');
  }
  console.log('Fresh browser restored all server graphs and opened encrypted Work graph');
} catch (error) {
  if (process.env.GITHUB_ACTIONS) {
    const message = String(error).replaceAll('%', '%25').replaceAll('\r', '%0D').replaceAll('\n', '%0A');
    console.error(`::error title=Browser workflow::${message}`);
  }
  await peer?.dump();
  await active?.dump(); throw error;
} finally {
  await peer?.close().catch(() => undefined);
  await active?.close().catch(() => undefined);
  for (const child of children) if (child.exitCode === null) child.kill();
  for (const directory of profiles) await rm(directory, { recursive: true, force: true, maxRetries: 5, retryDelay: 100 });
}
