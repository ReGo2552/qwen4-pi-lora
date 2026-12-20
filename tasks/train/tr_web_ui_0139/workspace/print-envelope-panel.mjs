import {mountSheet} from './print-envelope-sheet.mjs';
import { initial, change, visible } from './print-envelope-state.mjs';

const root = document.querySelector('#print-envelope');
const list = root.querySelector('[data-results]');
const start = root.querySelector('[data-start]');
const forms = [...root.querySelectorAll('form[data-intent]')];
let subjectSheet;
let current = initial();
let baseline = null;
let comparing = false;

function reading() {
  return visible(comparing && baseline !== null ? baseline : current);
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
  subjectSheet?.refresh();
}

function submit(event) {
  event.preventDefault();
  const form = event.currentTarget;
  const control = form.elements.namedItem('value');
  const intent = form.dataset.intent;
  const value = control ? control.value : '';
  dispatch(intent,value);
}

function dispatch(intent,value) {
  if (comparing) return;
  const next = change(current, intent, value);
  if (JSON.stringify(next) === JSON.stringify(current)) return;

  current = next;
  paint();
}

for (const form of forms) {
  form.addEventListener('submit', submit);
}

root.querySelector('[data-version="one"]').addEventListener('click', () => {
    if (!comparing) baseline = structuredClone(current);
    paint();
});

root.querySelector('[data-version="two"]').addEventListener('click', () => {
    if (baseline !== null) comparing = true;
    paint();
});

start.addEventListener('click', () => {
  current = initial();
  baseline = null; comparing = false;
  paint();
  forms[0]?.querySelector('button')?.focus();
});

subjectSheet=mountSheet(root.querySelector('[data-sheet]'),()=>comparing && baseline !== null ? baseline : current,dispatch);
paint();
