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

const passes = [
  ['Март', '2025-03-01', '2025-03-10'],
  ['Субботник', '2025-03-10', '2025-03-10'],
  ['Апрель', '2025-04-01', '2025-04-30']
];
function render() {
  const asof = $('#asof').value;
  if (!asof) return;
  let active = 0;
  $('#ledger tbody').replaceChildren(
    ...passes.map(([name, start, end]) => {
      const status = asof < start ? 'ожидается' : asof >= end ? 'закрыт' : 'активен';
      if (status === 'активен') active++;
      const tr = el('tr');
      tr.append(el('td', name), el('td', status));
      return tr;
    })
  );
  $('#active').textContent = active;
}
listen('#asof', 'change', render);
render();
