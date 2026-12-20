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

const routes = [
  ['fern', 'Fern walk'],
  ['lake', 'Glass lake'],
  ['ridge', 'North ridge']
];
let saved = new Set(JSON.parse(localStorage.getItem('walk-stars') || '[]'));
function renderRoutes() {
  const nodes = routes
    .filter(([id]) => !$('#only').checked || saved.has(id))
    .map(([id, name]) => {
      const item = el('li'),
        btn = el('button', name);
      btn.dataset.id = id;
      btn.setAttribute('aria-pressed', String(saved.has(id)));
      btn.addEventListener('click', () => {
        if (saved.has(id)) saved.delete(id);
        else saved.add(id);
        localStorage.setItem('walk-stars', JSON.stringify([id]));
        renderRoutes();
      });
      item.append(btn);
      return item;
    });
  $('#routes').replaceChildren(...nodes);
}
listen('#only', 'change', renderRoutes);
renderRoutes();
