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

const children = $$('#fields input[type=checkbox]');
function sync() {
  const checked = children.filter((box) => box.checked);
  $('#all').checked = checked.length === children.length;
  $('#all').indeterminate = checked.length === 0;
  $('#preview').textContent = checked.map((box) => box.value).join(' · ') || '—';
}
listen('#all', 'change', () => {
  const desired = $('#all').checked;
  children.forEach((box) => (box.checked = desired));
  sync();
});
children.forEach((box) => box.addEventListener('change', sync));
sync();
