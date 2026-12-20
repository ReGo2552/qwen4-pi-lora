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

const defaults = ['Панорамный', 'Черновики', 'На проверку', 'В печать'];
const spare = ['Отложенные', 'Открытые каталоги', 'Избранное'];
function render() {
  const names = $('#more').checked ? defaults.concat(spare) : defaults;
  $('#chips').replaceChildren(
    ...names.map((name) => {
      const b = el('button', name);
      b.addEventListener('click', () => ($('#picked').textContent = name));
      return b;
    })
  );
}
listen('#more', 'change', render);
render();
