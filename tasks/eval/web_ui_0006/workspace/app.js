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

let saved = $('#caption').textContent;
listen('#edit', 'click', () => {
  $('#draft').value = saved;
  $('#editor').showModal();
  $('#draft').focus();
});
function commit() {
  const clean = $('#draft').value.trim();
  if (!clean) return;
  saved = clean;
  $('#caption').textContent = saved;
  $('#editor').close();
}
listen('#cancel', 'click', () => $('#editor').close());
listen('#draft', 'input', () => {
  saved = $('#draft').value;
  $('#caption').textContent = saved;
});
listen('#commit', 'click', commit);
listen('#editor', 'close', () => $('#edit').focus());
