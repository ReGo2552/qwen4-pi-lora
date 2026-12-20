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

const sites = {
  birch: [
    ['b1', 'Рынок', 'Лесная 4'],
    ['b2', 'Ратуша', 'Мирная 9']
  ],
  lake: [
    ['l1', 'Маяк', 'Островная 6'],
    ['l2', 'Порт', 'Причал 7'],
    ['l3', 'Сад', 'Луговая 3']
  ]
};
const remembered = new Map();
function address() {
  const row = sites[$('#city').value].find((s) => s[0] === $('#site').value);
  $('#address').textContent = row?.[2] || '';
}
function switchCity() {
  const city = $('#city').value;
  $('#site').replaceChildren(
    ...sites[city].map(([key, title]) => new Option(title, key))
  );
  $('#site').value = sites[city][0][0];
  address();
}
listen('#city', 'change', switchCity);
listen('#site', 'change', () => {
  remembered.set($('#city').value, $('#site').value);
  address();
});
switchCity();
