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

let items = [];
function render() {
  $('#attachments').replaceChildren(
    ...items.map((file) => {
      const row = el('li', file.name + ' (' + file.size + ' B) ');
      const remove = el('button', 'Убрать');
      remove.addEventListener('click', () => {
        items = items.filter((x) => x !== file);
        render();
      });
      row.append(remove);
      return row;
    })
  );
  $('#total').textContent = items.reduce((sum, file) => sum + file.size, 0);
}
listen('#files', 'change', () => {
  for (const file of $('#files').files) {
    if (!items.some((x) => x.name === file.name)) items.push(file);
  }
  $('#files').value = '';
  render();
});
render();
