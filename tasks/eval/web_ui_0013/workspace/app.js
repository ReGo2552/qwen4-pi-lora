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

const scale = { m: 1, cm: 100 };
let metres;
function total() {
  $('#area').textContent =
    metres === null || $('#width').value === ''
      ? ''
      : (metres * Number($('#width').value)).toFixed(2);
}
function input() {
  const raw = $('#length').value;
  metres = raw === '' ? null : Number(raw) / scale[$('#unit').value];
  total();
}
function units() {
  const displayed = metres === null ? '' : String(Number(metres.toFixed(3)));
  $('#length').value = displayed;
  total();
}
listen('#length', 'input', input);
listen('#width', 'input', total);
listen('#unit', 'change', units);
input();
