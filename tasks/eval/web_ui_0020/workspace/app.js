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

const scenes = [
  ['Выход', 15],
  ['Пауза', 10],
  ['Дуэт', 30]
];
function time(total) {
  const day = Math.floor(total / 1440),
    clock = total % 1440;
  const two = (x) => String(x).padStart(2, '0');
  return two(Math.floor(clock / 60)) + ':' + two(clock % 60) + '';
}
function render() {
  const [h, m] = $('#start').value.split(':').map(Number);
  let cursor = h * 60 + m;
  $$('#show tbody tr').forEach((tr) => {
    tr.querySelector('.time').textContent = time(cursor);
    cursor += Math.max(0, Math.trunc(Number(tr.querySelector('input').value)));
  });
  $('#finish').textContent = time(cursor);
}
for (const [title, minutes] of scenes) {
  const tr = el('tr'),
    cell = el('td'),
    field = el('input');
  field.type = 'number';
  field.min = '0';
  field.value = minutes;
  field.addEventListener('input', render);
  cell.append(field);
  const start = el('td');
  start.className = 'time';
  tr.append(el('td', title), cell, start);
  $('#show tbody').append(tr);
}
listen('#start', 'input', render);
render();
