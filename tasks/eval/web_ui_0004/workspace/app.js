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

function calculate() {
  const raw = $('#total').value.trim().replace(',', '.');
  const n = Number($('#people').value);
  if (!/^\d+(?:\.\d{1,2})?$/.test(raw) || !Number.isInteger(n) || n < 1 || n > 12) {
    list('#shares', 'li', []);
    $('#error').textContent = 'Проверьте ввод';
    return;
  }
  const [whole, fraction = ''] = raw.split('.');
  const cents = Number(whole) * 100 + Number(fraction.padEnd(2, '0'));
  const quotient = Math.floor(cents / n),
    remainder = cents % n;
  list(
    '#shares',
    'li',
    Array.from({ length: n }, (_, i) => String(Math.round(cents / n)))
  );
  $('#error').textContent = '';
}
listen('#bill', 'submit', (e) => {
  e.preventDefault();
  calculate();
});
