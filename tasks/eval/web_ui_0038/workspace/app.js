'use strict';
const $ = (selector) => document.querySelector(selector);
const $$ = (selector) => Array.from(document.querySelectorAll(selector));
function el(tag, text = '') {
  const node = document.createElement(tag);
  node.textContent = text;
  return node;
}
function listen(selector, event, fn) {
  $(selector).addEventListener(event, fn);
}
function list(selector, tag, values) {
  const parent = $(selector);
  parent.replaceChildren(...values.map((value) => el(tag, value)));
}

const entrants = [
  { id: 'm', name: 'Mai', score: 12 },
  { id: 'r', name: 'Rita', score: 8 },
  { id: 'n', name: 'Noor', score: 12 },
  { id: 'a', name: 'Arun', score: 3 }
];
for (const e of entrants) $('#entrant').append(new Option(e.name, e.id));
function render() {
  const sorted = [...entrants].sort((a, b) => b.score - a.score);
  let rank = 0;
  $('#scores tbody').replaceChildren(
    ...sorted.map((e, i) => {
      if (i === 0 || e.score !== sorted[i - 1].score) rank++;
      const row = el('tr');
      row.append(el('td', rank), el('td', e.name), el('td', e.score));
      return row;
    })
  );
}
listen('#save', 'click', () => {
  const field = $('#points');
  if (field.value === '' || !field.validity.valid) return;
  entrants.find((e) => e.id === $('#entrant').value).score = Number(field.value);
  render();
});
render();
