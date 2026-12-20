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

const bolts = [
  ['Linen', 10],
  ['Cotton', 2],
  ['Jute', 2],
  ['Silk', 30]
];
let direction = 0;
function draw() {
  const rows = [...bolts];
  if (direction)
    rows.sort((a, b) => direction * String(a[1]).localeCompare(String(b[1])));
  $('#rows').replaceChildren(
    ...rows.map(([name, metres]) => {
      const tr = el('tr');
      tr.append(el('td', name), el('td', String(metres)));
      return tr;
    })
  );
  $('#length').setAttribute(
    'aria-sort',
    direction === 0 ? 'none' : direction === 1 ? 'ascending' : 'descending'
  );
}
listen('#sort', 'click', () => {
  direction = direction === 1 ? -1 : 1;
  draw();
});
draw();
