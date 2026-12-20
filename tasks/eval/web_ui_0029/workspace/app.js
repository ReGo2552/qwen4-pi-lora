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

const roots = [
  {
    id: 'paper',
    kids: [{ id: 'desk', kids: [{ id: 'log' }, { id: 'map' }] }, { id: 'folio' }]
  },
  { id: 'audio', kids: [{ id: 'reel' }] }
];
const open = new Set();
function flatten(nodes, depth, out) {
  for (const node of nodes) {
    const row = el('li');
    row.dataset.id = node.id;
    row.style.marginLeft = depth + 'rem';
    if (node.kids) {
      const b = el('button', node.id);
      b.dataset.toggle = node.id;
      b.setAttribute('aria-expanded', String(open.has(node.id)));
      b.addEventListener('click', () => {
        if (open.has(node.id)) {
          open.delete(node.id);
          for (const child of node.kids) open.delete(child.id);
        } else open.add(node.id);
        draw();
      });
      row.append(b);
    } else row.textContent = node.id;
    out.push(row);
    if (node.kids && open.has(node.id)) flatten(node.kids, depth + 1, out);
  }
}
function draw() {
  const rows = [];
  flatten(roots, 0, rows);
  $('#tree').replaceChildren(...rows);
}
draw();
