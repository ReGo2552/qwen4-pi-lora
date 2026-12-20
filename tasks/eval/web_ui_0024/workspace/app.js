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

const workshops = [
  [
    'Линогравюра',
    'Работа с эскизом.',
    'Дополнительно разбираем перенос рисунка, этапы печати и подготовку серии небольших листов.'
  ],
  ['Коллаж', 'Цвет и фактура в композиции из бумаги.', 'Встреча в классе.'],
  ['Шрифт', 'Буквицы.', 'Наброски.']
];
function render() {
  $('#shelf').replaceChildren(
    ...workshops.map(([title, intro, extra]) => {
      const card = el('article'),
        btn = el('button', 'Записаться');
      btn.addEventListener('click', () => ($('#chosen').textContent = title));
      card.append(
        el('h2', title),
        el('p', intro + ($('#detail').checked ? ' ' + extra : '')),
        btn
      );
      return card;
    })
  );
}
listen('#detail', 'change', render);
render();
