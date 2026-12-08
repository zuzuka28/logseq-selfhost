logseq.useSettingsSchema([
  { key: 'answer', type: 'number', default: 7, title: 'Saved answer', description: 'Persistence test value' }
]);
logseq.ready(() => {
  parent.postMessage({ selfhostFixture: true, answer: logseq.settings.answer }, '*');
});
