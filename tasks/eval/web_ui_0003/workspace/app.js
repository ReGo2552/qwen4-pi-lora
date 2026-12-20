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

const stamps = ['Bee', 'Birch', 'Coral', 'Dove', 'Elm', 'Fig', 'Gull'];
let index = 0;
function render() {
  const rows = stamps.filter((v) =>
    v.toLowerCase().includes($('#query').value.toLowerCase())
  );
  const count = Math.ceil(rows.length / 2);
  list('#items', 'li', rows.slice(index * 2, index * 2 + 2));
  $('#page').textContent = (count ? index + 1 : 0) + '/' + count;
  $('#prev').disabled = index === 0;
  $('#next').disabled = !count || index + 1 >= count;
}
listen('#prev', 'click', () => {
  index--;
  render();
});
listen('#next', 'click', () => {
  index++;
  render();
});
listen('#query', 'input', () => {
  render();
});
render();
