export type Document = Record<string, unknown>;
export type Category = 'installed' | 'settings' | 'preferences' | 'storage';

export function encodeKey(value: string): string {
  return btoa(String.fromCharCode(...new TextEncoder().encode(value))).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '');
}

function decodeKey(value: string): string {
  const base64 = value.replace(/-/g, '+').replace(/_/g, '/');
  return new TextDecoder().decode(Uint8Array.from(atob(base64), c => c.charCodeAt(0)));
}

export class Profile {
  private writes = new Map<string, Promise<void>>();
  private retries = new Map<string, () => Promise<void>>();
  constructor(private readonly request: typeof fetch = globalThis.fetch.bind(globalThis)) {}

  private url(category: Category, key?: string): string {
    return `/selfhost/profile/${category}${key === undefined ? '' : '/' + encodeKey(key)}`;
  }

  async load(category: Category, key: string): Promise<Document | undefined> {
    await this.writes.get(this.url(category, key));
    const response = await this.request(this.url(category, key), { credentials: 'same-origin', cache: 'no-store' });
    if (response.status === 404) return undefined;
    if (!response.ok) throw new Error('Could not read plugin data from the server.');
    return response.json();
  }

  async list(category: Category): Promise<Record<string, Document>> {
    await this.flush();
    const response = await this.request(this.url(category), { credentials: 'same-origin', cache: 'no-store' });
    if (!response.ok) throw new Error('Could not load the plugin list from the server.');
    const encoded: Record<string, Document> = await response.json();
    // Keep an ordinary object for the native ClojureScript mapper, with safe own properties.
    return Object.fromEntries(Object.entries(encoded).map(([key, value]) => [decodeKey(key), value]));
  }

  save(category: Category, key: string, value: Document): Promise<void> {
    return this.mutate(category, key, 'PUT', JSON.stringify(value));
  }

  delete(category: Category, key: string): Promise<void> {
    return this.mutate(category, key, 'DELETE');
  }

  private mutate(category: Category, key: string, method: string, body?: string): Promise<void> {
    const url = this.url(category, key);
    const pending = (this.writes.get(url) || Promise.resolve()).catch(() => undefined).then(async () => {
      const response = await this.request(url, {
        method, body, credentials: 'same-origin', cache: 'no-store',
        headers: { 'Content-Type': 'application/json' }
      });
      if (!response.ok) throw new Error('Plugin data has not been saved. Check your connection and Logseq session.');
    });
    this.writes.set(url, pending);
    this.retries.set(url, () => this.mutate(category, key, method, body));
    void pending.then(() => {
      if (this.writes.get(url) === pending) { this.writes.delete(url); this.retries.delete(url); }
    }, error => {
      // Keep failed writes visible to flush/logout instead of silently losing data.
      window.dispatchEvent(new CustomEvent('logseq-selfhost-save-error', { detail: String(error) }));
    });
    return pending;
  }

  async flush(): Promise<void> {
    await Promise.all([...this.writes.entries()].map(([url, pending]) => pending.catch(async () => {
      await this.retries.get(url)?.();
    })));
    window.dispatchEvent(new CustomEvent('logseq-selfhost-save-success'));
  }
  get pending(): boolean { return this.writes.size > 0; }
}
