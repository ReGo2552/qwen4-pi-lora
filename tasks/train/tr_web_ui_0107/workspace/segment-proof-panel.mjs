import {mountSheet} from './segment-proof-sheet.mjs';
import { initial, change, visible } from './segment-proof-state.mjs';

const root = document.querySelector('#segment-proof');
const list = root.querySelector('[data-results]');
const start = root.querySelector('[data-start]');
const forms = [...root.querySelectorAll('form[data-intent]')];
let subjectSheet;
let current = initial();
let parked = null;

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

  const next = change(current, intent, value);
  if (JSON.stringify(next) === JSON.stringify(current)) return;

  current = next;
  paint();
}

for (const form of forms) {
  form.addEventListener('submit', submit);
}

root.querySelector('[data-version="one"]').addEventListener('click', () => {
    parked = structuredClone(current);
    current = initial();
    paint();
});

root.querySelector('[data-version="two"]').addEventListener('click', () => {
    if (parked !== null) [current, parked] = [initial(), parked];
    paint();
});

start.addEventListener('click', () => {
  current = initial();
  parked = null;
  paint();
  forms[0]?.querySelector('button')?.focus();
});

subjectSheet=mountSheet(root.querySelector('[data-sheet]'),()=>current,dispatch);
paint();
