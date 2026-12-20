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

const sizes = [16, 20, 24],
  themes = ['paper', 'ink', 'sage'];
function read(key) {
  try {
    return JSON.parse(localStorage.getItem(key));
  } catch {
    return null;
  }
}
function load() {
  const v = read('reader.v2'),
    old = read('reader.v1');
  if (v && sizes.includes(v.size) && themes.includes(v.theme)) return v;
  if (old && old.size && old.theme) return old;
  return { size: 16, theme: 'paper' };
}
function apply(p) {
  $('#size').value = String(p.size);
  $('#theme').value = p.theme;
  $('#sample').style.fontSize = p.size + 'px';
  $('#sample').style.color = 'var(--' + p.theme + '-fg)';
  $('#sample').style.backgroundColor = 'var(--' + p.theme + '-bg)';
  localStorage.setItem('reader.v2', JSON.stringify({ size: p.size, theme: p.theme }));
}
function change() {
  apply({ size: Number($('#size').value), theme: $('#theme').value });
}
listen('#size', 'change', change);
listen('#theme', 'change', change);
apply(load());
