import { initial, change, visible } from './shuttle-tickets-state.mjs';

const root = document.querySelector('#shuttle-tickets');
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

const buttons = forms.map(form => form.querySelector('button[type=submit]'));
root.addEventListener('keydown', e => {
  if (e.key !== 'F6' || !buttons.includes(e.target)) return;
  e.preventDefault();
  const offset = e.shiftKey ? -1 : 1;
  const at = buttons.indexOf(e.target);
  const target = Math.max(0, Math.min(buttons.length - 1, at + offset));
  buttons[target].focus();
});
