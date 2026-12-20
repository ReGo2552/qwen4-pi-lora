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

const tags = [];
function draw() {
  $('#tags').replaceChildren(
    ...tags.map((tag, i) => {
      const row = el('li'),
        b = el('button', 'Remove');
      b.addEventListener('click', () => {
        tags.splice(i, 1);
        draw();
      });
      row.append(el('span', tag), b);
      return row;
    })
  );
  $('#length').textContent = tags.length;
}
listen('#entry', 'keydown', (e) => {
  if (e.key === 'Enter' || e.key === ',') {
    e.preventDefault();
    const label = e.target.value.trim().replace(/\s+/g, ' ');
    if (label && !tags.some((x) => x.toLowerCase() === label.toLowerCase()))
      tags.push(label);
    e.target.value = '';
    draw();
  } else if (e.key === 'Backspace') {
    e.preventDefault();
    tags.pop();
    draw();
  }
});
draw();
