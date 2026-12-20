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

const dirs = [
  'Архив',
  'Переписка редакции',
  'Материалы весеннего выпуска',
  'Фотографии',
  'Отбор'
];
function render() {
  $('#trail').textContent = dirs.slice(0, -1).join(' / ');
  $('#leaf').textContent = dirs.at(-1);
  $('#up').disabled = dirs.length < 2;
}
listen('#up', 'click', () => {
  if (dirs.length > 1) dirs.pop();
  render();
});
render();
