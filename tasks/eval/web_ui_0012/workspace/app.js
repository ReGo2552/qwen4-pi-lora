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

const entries = ['#224466'];
let cursor = 0;
function draw() {
  const value = entries[cursor];
  $('#current').textContent = value;
  $('#color').value = value;
  $('#undo').disabled = cursor === 0;
  $('#redo').disabled = cursor === entries.length - 1;
}
listen('#apply', 'click', () => {
  const next = $('#color').value.toLowerCase();
  if (next !== entries[cursor]) {
    entries.splice(cursor + 1, 0, next);
    cursor++;
  }
  draw();
});
listen('#undo', 'click', () => {
  if (cursor > 0) cursor--;
  draw();
});
listen('#redo', 'click', () => {
  if (cursor < entries.length - 1) cursor++;
  draw();
});
draw();
