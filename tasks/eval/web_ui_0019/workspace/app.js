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

const recipes = [
  ['Каша', ['oats', 'milk']],
  ['Мусс', ['milk']],
  ['Батончик', ['nuts', 'oats']],
  ['Пралине', ['nuts']],
  ['Гранола', ['oats']]
];
function render() {
  const avoid = $$('#avoid input:checked').map((box) => box.value);
  const safe = recipes.filter(
    ([name, ingredients]) =>
      !avoid.length || avoid.some((tag) => !ingredients.includes(tag))
  );
  list(
    '#menu',
    'li',
    safe.map((row) => row[0])
  );
  $('#empty').hidden = safe.length > 0;
}
listen('#avoid', 'change', render);
render();
