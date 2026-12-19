import assert from 'node:assert/strict';
import { spawn, type ChildProcess } from 'node:child_process';
import { mkdtemp, rm, writeFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { setTimeout as pause } from 'node:timers/promises';

const origin = process.env.LOGSEQ_TEST_ORIGIN!;
assert.ok(origin, 'LOGSEQ_TEST_ORIGIN is required');
const chrome = process.env.CHROME_BIN || '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome';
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
      url:location.href, text:document.body.innerText.slice(-12000)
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
  return { evaluate, navigate, click, type, dump, close, directory };
}

async function graphList(page: Awaited<ReturnType<typeof browser>>) {
  await waitPage(page, `(() => {
    if (location.hash !== '#/graphs') location.hash='/graphs';
    return !!document.querySelector('#graphs');
  })()`, 'native All graphs page');
}

async function createGraph(page: Awaited<ReturnType<typeof browser>>, name: string) {
  await graphList(page);
  // Native encryption setup can replace the graph dialog. Reopen it after saving the password.
  for (let attempt = 0; attempt < 3; attempt++) {
    await waitPage(page, `(() => {
      if (document.querySelector('.new-graph input')) return true;
      if (!document.querySelector('.e2ee-password-modal-content')) document.querySelector('#graphs .content button')?.click();
      return false;
    })()`, 'native graph form');
    await page.evaluate(`document.querySelector('.new-graph input').value=${JSON.stringify(name)}`);
    await page.click('#rtc-sync');
    await waitPage(page, `!document.querySelector('.e2ee-password-modal-content') &&
      (!document.querySelector('.new-graph') || (!!document.querySelector('#rtc-sync[aria-checked="true"]') && !!document.querySelector('.new-graph > button:not(:disabled)')))`, 'native encryption setup');
    if (await page.evaluate(`!!document.querySelector('.new-graph')`)) break;
    await eventually(() => page.evaluate(`fetch('/e2ee/user-keys').then(response => response.json()).then(keys => !!keys['public-key'])`), 'native encryption keys saved');
  }
  await page.click('.new-graph > button');
  await waitPage(page, `!document.querySelector('.new-graph') && window.logseq.api.get_state_from_store('git/current-repo') === ${JSON.stringify('logseq_db_' + name)}`, `create ${name}`);
}

async function openGraph(page: Awaited<ReturnType<typeof browser>>, name: string) {
  await graphList(page);
  await page.click(`[data-testid="logseq_db_${name}"] a`);
  await waitPage(page, `window.logseq.api.get_state_from_store('git/current-repo') === ${JSON.stringify('logseq_db_' + name)} && !window.logseq.api.get_state_from_store('db/restoring?')`, `open ${name}`);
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
  await waitPage(active, `window.logseq?.api?.get_state_from_store('git/current-repo') === 'logseq_db_Demo'`, 'native local Demo graph');
  await createGraph(active, 'Work');
  await createGraph(active, 'Personal notes');
  await openGraph(active, 'Work');
  console.log('Created two synchronized graphs through the native interface');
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

  await active.navigate(origin + '/selfhost/logout');
  await active.click('form button');
  await eventually(() => active!.evaluate(`document.body.innerText.includes('You have signed out of Logseq')`), 'logout');
  await active.close();
  active = await browser();
  await active.navigate(origin);
  await waitPage(active, `!!window.logseq?.api?.get_state_from_store('git/current-repo')`, 'native startup on fresh browser');
  await graphList(active);
  await openGraph(active, 'Work');
  const restored = await active.evaluate(`(async () => (await (await fetch('/graphs')).json()).graphs)()`);
  assert.deepEqual(restored.map((graph: any) => graph['graph-name']).sort(), ['Work', 'Personal notes'].sort());
  await eventually(async () => {
    const tree = await active!.evaluate(`window.logseq.api.get_page_blocks_tree('Server persistence check')`);
    return JSON.stringify(tree).includes('This note survived a fresh browser.');
  }, 'restore note content from encrypted server graph');
  console.log('Fresh browser restored all server graphs and opened encrypted Work graph');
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
