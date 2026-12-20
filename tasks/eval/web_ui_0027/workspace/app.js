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

listen('#edition', 'submit', (e) => {
  e.preventDefault();
  const code = $('#code').value.trim(),
    title = $('#title').value.trim();
  $('#summary').textContent =
    code && title ? 'Принято: ' + code + ' · ' + title : 'Заполните оба поля';
});
