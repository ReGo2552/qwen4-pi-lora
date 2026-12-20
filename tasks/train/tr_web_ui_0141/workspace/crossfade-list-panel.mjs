import { initial, change, visible } from './crossfade-list-state.mjs';

const root = document.querySelector('#crossfade-list');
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

const memoryPrefix = "crossfade-list:field:";

for (const form of forms) {
  const field = form.elements.namedItem('value');
  if (!field) continue;
  const key = memoryPrefix + 'entry';
  try {
    const saved = localStorage.getItem(key);
    if (saved !== null) field.value = saved;
  } catch { /* The widget may also run with device storage disabled. */ }
  for (const event of ['input','change']) {
    field.addEventListener(event, () => {
      try { localStorage.setItem(key,field.value); } catch {}
    });
  }
}
