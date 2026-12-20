import { initial, change, visible } from './hourglass-shutter-state.mjs';

const root = document.querySelector('#hourglass-shutter');
const list = root.querySelector('[data-results]');
const start = root.querySelector('[data-start]');
const forms = [...root.querySelectorAll('form[data-intent]')];
let current = initial();


function reading() {
  return visible(current);
}

function paint() {
  const fragment = document.createDocumentFragment();
  for (const [label, value] of Object.entries(reading())) {
    const term = document.createElement('dt');
    const detail = document.createElement('dd');
    term.textContent = label;
    detail.dataset.field = label;
    detail.textContent = String(value);
    fragment.append(term, detail);
  }
  list.replaceChildren(fragment);
}

function submit(event) {
  event.preventDefault();
  const form = event.currentTarget;
  const control = form.elements.namedItem('value');
  const intent = form.dataset.intent;
  const value = control ? control.value : '';

  const next = change(current, intent, value);
  if (JSON.stringify(next) === JSON.stringify(current)) return;

  current = next;
  paint();
}

for (const form of forms) {
  form.addEventListener('submit', submit);
}

start.addEventListener('click', () => {
  current = initial();

  paint();
  forms[0]?.querySelector('button')?.focus();
});

paint();

const openButton = root.querySelector('#inspect');
const monitor = root.querySelector('#monitor');
openButton.addEventListener('click', () => {
  const snapshot = document.createDocumentFragment();
  for (const [k,v] of Object.entries(reading())) {
    const term = document.createElement('dt');
    const desc = document.createElement('dd');
    term.textContent = k;
    desc.textContent = String(v);
    snapshot.append(term,desc);
  }
  monitor.querySelector('dl').replaceChildren(snapshot);
  monitor.showModal();
});
monitor.querySelector('button').addEventListener('click', () => monitor.close());
monitor.addEventListener('close', () => { start.focus(); });
