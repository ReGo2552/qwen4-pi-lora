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

const shifts = Array.from({ length: 42 }, (_, i) => ({
  id: i + 1,
  kind: i % 2 ? 'eve' : 'day'
}));
function draw() {
  const kind = $('#kind').value,
    picked = shifts.filter((s) => !kind || s.kind === kind);
  list(
    '#entries',
    'li',
    picked.map((s) => (s.kind === 'day' ? 'День ' : 'Вечер ') + s.id)
  );
  $('#shown').textContent = picked.length;
  $('#window').scrollTop = 0;
}
listen('#kind', 'change', draw);
draw();
