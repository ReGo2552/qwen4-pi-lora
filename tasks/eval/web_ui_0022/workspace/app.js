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

const receipts = [
  ['R14', '2025-05-04', 'Зал', 'Печать буклетов', 'карта', '1200'],
  ['R21', '2025-06-02', 'Цех', 'Бумага для упаковки', 'наличные', '450'],
  ['R22', '2025-06-03', 'Зал', 'Этикетки', 'карта', '310']
];
function render() {
  const month = $('#period').value;
  $('#receipts tbody').replaceChildren(
    ...receipts
      .filter((row) => !month || row[1].slice(5, 7) === month)
      .map((row) => {
        const tr = el('tr');
        tr.append(...row.map((col) => el('td', col)));
        return tr;
      })
  );
}
listen('#period', 'change', render);
render();
