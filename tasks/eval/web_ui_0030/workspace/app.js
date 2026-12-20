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

const pk = 'minutes.final',
  dk = 'minutes.draft';
let published = localStorage.getItem(pk) ?? 'Meeting opened.';
function restore() {
  $('#published').textContent = published;
  $('#draft').value = published;
}
listen('#draft', 'input', () => localStorage.setItem(dk, $('#draft').value));
listen('#publish', 'click', () => {
  const text = $('#draft').value.trim();
  if (!text) return;
  published = text;
  localStorage.setItem(pk, text);
  localStorage.setItem(dk, text);
  restore();
});
listen('#discard', 'click', () => {
  localStorage.setItem(dk, published);
  restore();
});
restore();
