import { Profile, encodeKey, type Document } from './profile';

export const profile = new Profile();

type Plugin = Document & { key?: string; id?: string; url?: string; webPkg?: Document; theme?: boolean };

function pluginRecord(plugin: Plugin): Document {
  return { key: plugin.key || plugin.id, url: plugin.url, webPkg: plugin.webPkg, theme: plugin.theme || false };
}

function storageKey(plugin: string, file: string): string { return JSON.stringify([plugin, file]); }

async function binary(content: unknown): Promise<{ data: string; binary: boolean }> {
  if (typeof content === 'string') return { data: content, binary: false };
  let bytes: Uint8Array;
  if (content instanceof Blob) bytes = new Uint8Array(await content.arrayBuffer());
  else if (content instanceof ArrayBuffer) bytes = new Uint8Array(content);
  else if (ArrayBuffer.isView(content)) bytes = new Uint8Array(content.buffer, content.byteOffset, content.byteLength);
  else if (content && typeof content === 'object' && 'data' in content && Array.isArray(content.data)) bytes = new Uint8Array(content.data);
  else return { data: String(content), binary: false };
  let text = '';
  for (const byte of bytes) text += String.fromCharCode(byte);
  return { data: btoa(text), binary: true };
}

const plugins = {
  loadPreferences: async () => await profile.load('preferences', 'all') || {},
  savePreferences: (data: Document) => profile.save('preferences', 'all', data),
  loadSettings: async (key: string) => [`server:${key}`, await profile.load('settings', key) || {}],
  saveSettings: (key: string, data: Document) => profile.save('settings', key, data),
  deleteSettings: (key: string) => profile.delete('settings', key),
  loadInstalled: () => profile.list('installed'),
  saveInstalled: (plugin: Plugin, remove = false) => {
    const key = String(plugin.key || plugin.id || '');
    if (!key) throw new Error('Plugin identifier is missing.');
    return remove ? profile.delete('installed', key) : profile.save('installed', key, pluginRecord(plugin));
  },
  deleteInstalled: (key: string) => profile.delete('installed', key),
  storageWrite: async (plugin: string, file: string, content: unknown) => {
    await profile.save('storage', storageKey(plugin, file), await binary(content));
    return file;
  },
  storageRead: async (plugin: string, file: string) => {
    const value = await profile.load('storage', storageKey(plugin, file));
    if (!value) throw new Error('Plugin file does not exist.');
    return value.binary ? Uint8Array.from(atob(String(value.data)), c => c.charCodeAt(0)) : value.data;
  },
  storageDelete: (plugin: string, file: string) => profile.delete('storage', storageKey(plugin, file)),
  storageExists: async (plugin: string, file: string) => !!await profile.load('storage', storageKey(plugin, file)),
  storageList: async (plugin: string) => Object.keys(await profile.list('storage')).map(key => JSON.parse(key) as [string, string]).filter(([owner]) => owner === plugin).map(([, file]) => file),
  storageClear: async (plugin: string) => {
    for (const file of await plugins.storageList(plugin)) await plugins.storageDelete(plugin, file);
  }
};

declare global {
  interface Window {
    logseqSelfhostPlugins: typeof plugins;
    logseqSelfhostResourceURL: (base: string, path: string, version: string) => string;
    logseqSelfhostEntryURL: (entry: string) => string;
    logseqSelfhostLogout: () => Promise<void>;
  }
}

async function migrateLegacy(): Promise<void> {
  // Read only plugin records. Graph databases and unsynced graph data are untouched.
  const database = await new Promise<IDBDatabase | undefined>(resolve => {
    const request = indexedDB.open('localforage', 2);
    request.onupgradeneeded = () => {
      if (!request.result.objectStoreNames.contains('keyvaluepairs')) request.result.createObjectStore('keyvaluepairs');
    };
    request.onerror = () => resolve(undefined);
    request.onsuccess = () => resolve(request.result);
  });
  if (!database || !database.objectStoreNames.contains('keyvaluepairs')) { database?.close(); return; }
  try {
    const records = await new Promise<Array<[IDBValidKey, unknown]>>((resolve, reject) => {
      const transaction = database.transaction('keyvaluepairs', 'readonly');
      const cursor = transaction.objectStore('keyvaluepairs').openCursor();
      const values: Array<[IDBValidKey, unknown]> = [];
      cursor.onerror = () => reject(cursor.error);
      cursor.onsuccess = () => {
        if (!cursor.result) { resolve(values); return; }
        values.push([cursor.result.key, cursor.result.value]); cursor.result.continue();
      };
    });
    for (const [key, value] of records) {
      if (typeof key !== 'string' || !key.startsWith('LSPUserDotRoot/') || !value || typeof value !== 'object') continue;
      let imported = false;
      if (key.endsWith('/installed-plugins-for-web/all.json')) {
        for (const [id, plugin] of Object.entries(value as Record<string, Plugin>)) {
          if (!await profile.load('installed', id)) await profile.save('installed', id, pluginRecord(plugin));
        }
        imported = true;
      } else if (key.endsWith('/preferences.json')) {
        if (!await profile.load('preferences', 'all')) await profile.save('preferences', 'all', value as Document);
        imported = true;
      } else {
        const settings = key.match(/\/settings\/([^/]+)\.json$/);
        if (settings) {
          if (!await profile.load('settings', settings[1])) await profile.save('settings', settings[1], value as Document);
          imported = true;
        }
      }
      if (imported) await new Promise<void>((resolve, reject) => {
        const transaction = database.transaction('keyvaluepairs', 'readwrite');
        transaction.objectStore('keyvaluepairs').delete(key);
        transaction.oncomplete = () => resolve(); transaction.onerror = () => reject(transaction.error);
      });
    }
  } finally { database.close(); }
}

export async function initializePlugins(): Promise<void> {
  const response = await fetch('/selfhost/plugin-grant', { credentials: 'same-origin', cache: 'no-store' });
  if (!response.ok) throw new Error('Не удалось открыть серверное хранилище плагинов.');
  const { grant }: { grant: string } = await response.json();
  window.logseqSelfhostPlugins = plugins;
  window.logseqSelfhostResourceURL = (base, path, version) => {
    const resource = new URL(path, base.replace(/\/?$/, '/'));
    if (resource.protocol !== 'https:') throw new Error('Web plugins must use HTTPS.');
    const encoded = encodeKey(JSON.stringify({ url: resource.origin, version }));
    return `${location.origin}/selfhost/plugin-assets/${grant}/${encoded}${resource.pathname}${resource.search}${resource.hash}`;
  };
  window.logseqSelfhostEntryURL = entry => {
    const url = new URL(entry);
    if (/\.(?:mjs|js)$/.test(url.pathname)) url.pathname += '.selfhost.html';
    return url.href;
  };
  window.logseqSelfhostLogout = async () => { await profile.flush(); location.assign('/selfhost/logout'); };
  window.addEventListener('beforeunload', event => { if (profile.pending) event.preventDefault(); });
  window.addEventListener('online', () => { void profile.flush().catch(() => undefined); });
  window.addEventListener('logseq-selfhost-save-success', () => { document.getElementById('selfhost-save-error')?.remove(); });
  window.addEventListener('logseq-selfhost-save-error', event => {
    let notice = document.getElementById('selfhost-save-error');
    if (!notice) { notice = document.createElement('p'); notice.id = 'selfhost-save-error'; notice.setAttribute('role', 'alert'); Object.assign(notice.style, { position: 'fixed', bottom: '1rem', right: '1rem', zIndex: '2147483647', background: '#7f1d1d', color: 'white', padding: '1rem', maxWidth: '30rem' }); document.body.append(notice); }
    notice.textContent = (event as CustomEvent<string>).detail;
  });
  await migrateLegacy();
}
