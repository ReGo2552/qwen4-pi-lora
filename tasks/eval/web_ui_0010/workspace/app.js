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

function render() {
  const rows = $('#raw')
    .value.split(/\r?\n/)
    .map((x) => x.trim().replace(/\s+/g, ' '))
    .filter(Boolean);
  const seen = new Set(),
    unique = [];
  for (const name of rows) {
    const key = name;
    if (seen.has(key)) continue;
    seen.add(key);
    unique.push(name);
  }
  list('#names', 'li', unique);
  $('#stats').textContent = unique.length + ' / ' + rows.length;
}
listen('#raw', 'input', render);
render();
