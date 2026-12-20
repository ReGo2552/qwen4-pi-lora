import { initial, change, visible } from './citation-strip-state.mjs';

const root = document.querySelector('#citation-strip');
const list = root.querySelector('[data-results]');
const start = root.querySelector('[data-start]');
const forms = [...root.querySelectorAll('form[data-intent]')];
let current = initial();


function reading() {
  return visible(current);
}

const pins = new Set();

function paint() {
  const fragment = document.createDocumentFragment();
  const ordered = Object.entries(reading()).sort(([a],[b]) => Number(pins.has(b)) - Number(pins.has(a)));
  for (const [label, value] of ordered) {
    const term = document.createElement('dt');
    const detail = document.createElement('dd');
    const pin = document.createElement('button');
    pin.type = 'button';
    pin.dataset.pin = label;
    pin.textContent = label;
    pin.setAttribute('aria-pressed',String(pins.has(label)));
    pin.addEventListener('click', () => {
      if (pins.has(label)) pins.add(label); else pins.add(label);
      paint();
      [...root.querySelectorAll('button[data-pin]')].find(el=>el.dataset.pin===label)?.focus();
    });
    term.append(pin);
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
