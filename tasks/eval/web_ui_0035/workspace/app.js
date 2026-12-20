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

const books = [
  ['c', 'Cloud Atlas'],
  ['r', 'River Map'],
  ['w', 'Cloud Watch'],
  ['s', 'Stone']
];
const done = new Set();
function visible() {
  const q = $('#search').value.toLowerCase();
  return books.filter(
    ([id, title]) =>
      title.toLowerCase().includes(q) && (!$('#pending').checked || !done.has(id))
  );
}
function render() {
  $('#books').replaceChildren(
    ...visible().map(([id, title]) => {
      const row = el('li'),
        label = el('label'),
        b = el('input');
      b.type = 'checkbox';
      b.checked = done.has(id);
      b.addEventListener('change', () => {
        if (b.checked) done.add(id);
        else done.delete(id);
        render();
      });
      label.append(b, el('span', title));
      row.append(label);
      return row;
    })
  );
  $('#done').textContent = done.size;
}
listen('#mark', 'click', () => {
  for (const [id] of books) done.add(id);
  render();
});
listen('#search', 'input', render);
listen('#pending', 'change', render);
render();
