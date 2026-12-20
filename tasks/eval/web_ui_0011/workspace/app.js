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

const selected = new Set();
let anchor = null;
function setPage(n, on) {
  if (on) selected.add(n);
  else selected.delete(n);
}
function draw() {
  $$('#pages button').forEach((b) =>
    b.setAttribute('aria-pressed', String(selected.has(+b.dataset.page)))
  );
  $('#selected').textContent = [...selected].sort((a, b) => a - b).join(',');
}
for (let n = 1; n <= 8; n++) {
  const b = el('button', String(n));
  b.dataset.page = n;
  b.addEventListener('click', (e) => {
    const on = !selected.has(n);
    if (e.shiftKey && anchor !== null) {
      for (let i = anchor; i <= n; i++) setPage(i, on);
    } else {
      setPage(n, on);
      anchor = n;
    }
    draw();
  });
  $('#pages').append(b);
}
draw();
