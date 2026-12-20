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

let year, month, wanted;
function start() {
  const [y, m, d] = $('#anchor').value.split('-').map(Number);
  if (!y || !m || !d) return;
  year = y;
  month = m - 1;
  wanted = d;
  draw();
}
function draw() {
  const last = new Date(Date.UTC(year, month + 1, 0)).getUTCDate();
  const day = (wanted = Math.min(last, wanted));
  const two = (x) => String(x).padStart(2, '0');
  $('#period').textContent = [year, two(month + 1), two(day)].join('-');
}
function move(step) {
  const first = new Date(Date.UTC(year, month + step, 1));
  year = first.getUTCFullYear();
  month = first.getUTCMonth();
  draw();
}
listen('#anchor', 'change', start);
listen('#previous', 'click', () => move(-1));
listen('#next', 'click', () => move(1));
start();
