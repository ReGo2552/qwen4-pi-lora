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

const catalog = [
  ['Порода', 'stone'],
  ['Полотно', 'cloth'],
  ['Мрамор', 'stone'],
  ['Лён', 'cloth'],
  ['Кварц', 'stone'],
  ['Вельвет', 'cloth']
];
function render() {
  const selected = $('#series').value;
  $('#gallery').replaceChildren(
    ...catalog
      .filter((x) => !selected || x[1] === selected)
      .map(([name, group]) => {
        const card = el('article');
        card.append(
          el('h2', name),
          el('p', group === 'stone' ? 'Образец камня' : 'Образец ткани')
        );
        return card;
      })
  );
}
listen('#series', 'change', render);
render();
