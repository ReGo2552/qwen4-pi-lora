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

const items = [
  ['a', 'Вода'],
  ['b', 'Двор'],
  ['c', 'Лес'],
  ['d', 'Камни']
];
function render(focusId, focusStep) {
  $('#queue').replaceChildren(
    ...items.map(([id, title], i) => {
      const row = el('li');
      row.dataset.id = id;
      row.append(el('span', title));
      for (const step of [-1, 1]) {
        const button = el('button', step < 0 ? 'Вверх' : 'Вниз');
        button.dataset.step = step;
        button.disabled = i + step < 0 || i + step >= items.length;
        button.addEventListener('click', () => {
          const j = i + step;
          [items[i], items[j]] = [items[j], items[i]];
          render(items[i][0], step);
        });
        row.append(button);
      }
      return row;
    })
  );
  const restore = [...$('#queue').querySelectorAll('li')].find(
    (row) => row.dataset.id === focusId
  );
  const target = restore?.querySelector('[data-step="' + focusStep + '"]');
  if (target && !target.disabled) target.focus();
}
render();
