interface Graph { id: string; name: string; current: boolean }
interface GraphAPI {
  list: () => Promise<Graph[]>;
  create: (name: string, encrypted: boolean) => Promise<unknown>;
  open: (id: string) => Promise<unknown>;
  plugins: () => void;
}

declare global {
  interface Window {
    logseqSelfhostAskGraph: (create?: GraphAPI['create']) => Promise<{ name: string; encrypted: boolean }>;
    logseqSelfhostChooseGraph: (graphs: Graph[]) => Promise<string | null>;
    logseqSelfhostMount: (api: GraphAPI) => void;
  }
}

function dialog(title: string): HTMLDialogElement {
  const element = document.createElement('dialog');
  element.dataset.selfhostDialog = 'true';
  Object.assign(element.style, { padding: '1.75rem', border: '1px solid #94a3b8', borderRadius: '12px', width: 'min(90vw, 32rem)', color: 'var(--ls-primary-text-color, #222)', background: 'var(--ls-primary-background-color, white)' });
  const heading = document.createElement('h2'); heading.textContent = title;
  Object.assign(heading.style, { fontSize: '1.3rem', marginBottom: '1rem' });
  element.append(heading); document.body.append(element); element.showModal();
  return element;
}

function button(text: string, action: () => void): HTMLButtonElement {
  const element = document.createElement('button'); element.type = 'button'; element.textContent = text;
  Object.assign(element.style, { padding: '.45rem .7rem', border: '1px solid #94a3b8', borderRadius: '6px', margin: '.25rem' });
  element.addEventListener('click', action); return element;
}

async function askGraph(create?: GraphAPI['create'], allowCancel = true): Promise<{ name: string; encrypted: boolean }> {
  return new Promise(resolve => {
    const modal = dialog('New graph');
    const form = document.createElement('form');
    const name = document.createElement('input'); name.name = 'graph-name'; name.required = true; name.maxLength = 128;
    name.placeholder = 'For example, Work or Personal notes'; name.setAttribute('aria-label', 'Graph name');
    Object.assign(name.style, { display: 'block', width: '100%', padding: '.65rem', border: '1px solid #94a3b8', borderRadius: '6px' });
    const label = document.createElement('label'); const encrypted = document.createElement('input'); encrypted.type = 'checkbox'; encrypted.checked = true;
    label.append(encrypted, document.createTextNode(' End-to-end encryption')); Object.assign(label.style, { display: 'block', margin: '1rem 0' });
    const note = document.createElement('p'); note.textContent = 'This graph will be saved on the server. You can create multiple graphs and switch between them.';
    const error = document.createElement('p'); error.setAttribute('role', 'alert'); error.style.color = '#dc2626';
    const submit = button('Create graph', () => form.requestSubmit()); submit.dataset.testid = 'create-graph';
    form.append(name, label, note, error, submit); modal.append(form);
    // Startup requires an explicit name; an existing graph can still be selected separately.
    modal.addEventListener('cancel', event => { if (!allowCancel) event.preventDefault(); else modal.remove(); });
    form.addEventListener('submit', async event => {
      event.preventDefault();
      const value = name.value.trim();
      if (!value || /[\\/:*?"<>|#]/.test(value)) { error.textContent = 'Enter a name without these characters: \\ / : * ? " < > | #.'; return; }
      submit.disabled = true; error.textContent = '';
      try {
        if (create) await create(value, encrypted.checked);
        modal.close(); modal.remove(); resolve({ name: value, encrypted: encrypted.checked });
      } catch (reason) { error.textContent = reason instanceof Error ? reason.message : String(reason); submit.disabled = false; }
    });
    name.focus();
  });
}

window.logseqSelfhostAskGraph = create => askGraph(create, false);
window.logseqSelfhostChooseGraph = graphs => new Promise(resolve => {
  const modal = dialog('Choose a graph');
  for (const graph of graphs) {
    const entry = button(graph.name, () => { modal.close(); modal.remove(); resolve(graph.id); });
    entry.style.display = 'block'; modal.append(entry);
  }
  modal.append(button('+ New graph', () => { modal.close(); modal.remove(); resolve(null); }));
  modal.addEventListener('cancel', event => event.preventDefault());
});

window.logseqSelfhostMount = api => {
  document.getElementById('selfhost-toolbar')?.remove();
  const toolbar = document.createElement('nav'); toolbar.id = 'selfhost-toolbar'; toolbar.setAttribute('aria-label', 'Graphs and plugins');
  Object.assign(toolbar.style, { position: 'fixed', right: '1rem', bottom: '1rem', zIndex: '1000', borderRadius: '9px', padding: '.25rem', boxShadow: '0 2px 12px #0003', background: 'var(--ls-primary-background-color, white)' });
  toolbar.append(button('Graphs', async () => {
    const modal = dialog('My graphs'); const status = document.createElement('p'); status.textContent = 'Loading…'; modal.append(status);
    try {
      const graphs = await api.list(); status.remove();
      for (const graph of graphs) {
        const entry = button(`${graph.current ? '✓ ' : ''}${graph.name}`, async () => {
          entry.disabled = true;
          try { await api.open(graph.id); modal.close(); modal.remove(); }
          catch (error) { status.textContent = String(error); modal.append(status); entry.disabled = false; }
        });
        entry.style.display = 'block'; modal.append(entry);
      }
      modal.append(button('+ New graph', () => { modal.close(); modal.remove(); void askGraph(api.create); }));
    } catch (error) { status.textContent = String(error); }
    modal.addEventListener('close', () => modal.remove());
  }), button('+ New graph', () => { void askGraph(api.create); }), button('Plugins', api.plugins));
  document.body.append(toolbar);
};

export {};
