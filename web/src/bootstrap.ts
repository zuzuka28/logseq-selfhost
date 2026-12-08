import { initializePlugins } from './plugins';
import './graphs';

interface Tokens {
  id_token: string;
  access_token: string;
  refresh_token: string;
}

declare global {
  interface Window { logseqSelfhostReady: Promise<void> }
}

async function initialize(): Promise<void> {
  const response = await fetch('/selfhost/session', { credentials: 'same-origin', cache: 'no-store' });
  if (!response.ok) throw new Error('Войдите заново через Authentik.');
  const tokens: Tokens = await response.json();
  const payload = JSON.parse(new TextDecoder().decode(Uint8Array.from(
    atob(tokens.id_token.split('.')[1].replace(/-/g, '+').replace(/_/g, '/')), c => c.charCodeAt(0)
  )));
  const previous = localStorage.getItem('selfhost-user-id');
  if (previous && previous !== payload.sub) {
    throw new Error('В этом профиле браузера остались локальные графы другого пользователя. Используйте отдельный профиль или войдите прежним пользователем, сохраните изменения и выйдите из Logseq.');
  }
  localStorage.setItem('selfhost-user-id', payload.sub);
  localStorage.setItem('sync-server-url', location.origin);
  localStorage.setItem('id-token', tokens.id_token);
  localStorage.setItem('access-token', tokens.access_token);
  localStorage.setItem('refresh-token', tokens.refresh_token);
  await initializePlugins();
}

window.logseqSelfhostReady = initialize().catch((error: unknown) => {
  const container = document.getElementById('root') || document.body;
  const message = document.createElement('p');
  message.textContent = error instanceof Error ? error.message : 'Не удалось открыть Logseq.';
  const link = document.createElement('a');
  link.href = '/selfhost/account';
  link.textContent = 'Управление сеансом';
  container.replaceChildren(message, link);
  throw error; // The ClojureScript entrypoint must never start on an account mismatch.
});

export {};
