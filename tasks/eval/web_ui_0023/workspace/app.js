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

const narrow = matchMedia('(max-width: 600px)');
let open = false;
function refresh() {
  $('#nav').hidden = !open;
  $('#toggle').hidden = !narrow.matches;
  $('#toggle').setAttribute('aria-expanded', String(narrow.matches && open));
}
narrow.addEventListener('change', () => {
  open = false;
  refresh();
});
listen('#toggle', 'click', () => {
  open = !open;
  refresh();
});
$$('#nav button').forEach((b) =>
  b.addEventListener('click', () => {
    $('#heading').textContent = b.textContent;
    if (narrow.matches) open = false;
    refresh();
  })
);
refresh();
