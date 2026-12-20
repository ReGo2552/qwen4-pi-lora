'use strict';
const form = document.querySelector('form');
const status = document.getElementById('result');
function display(value) {
  status.textContent = String(value);
}
const operations = ["carve", "impression", "refill"];
const entry = document.getElementById('entry');
const tray = document.getElementById('commands');
const trail = document.getElementById('trail');
const log = [];
function refresh() {
  const view = document.createDocumentFragment();
  for (const [command, value] of log) {
    const row = document.createElement('li');
    row.textContent = [command, value].filter(Boolean).join(' · ');
    view.append(row);
  }
  trail.replaceChildren(view);
  display(calculate(log, ''));
}
for (const code of operations) {
  const button = document.createElement('button');
  button.type = 'button';
  button.textContent = code;
  button.dataset.command = code;
  button.addEventListener('click', () => {
    log.push([code, entry.value.trim()]);
    entry.value = '';
    refresh();
  });
  if (code !== operations.at(-1)) tray.append(button);
}
form.addEventListener('submit', event => event.preventDefault());
form.addEventListener('reset', event => { event.preventDefault(); log.length=0; entry.value=''; refresh(); });
refresh();
