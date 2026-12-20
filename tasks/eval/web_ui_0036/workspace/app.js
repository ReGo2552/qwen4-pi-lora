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

const content = {
  index: ['Index', 'All notebook sections.'],
  sketches: ['Sketches', 'Drawings from the walks.'],
  glossary: ['Glossary', 'Local terms and names.']
};
function draw() {
  const requested = location.hash.slice(1),
    key = Object.hasOwn(content, requested) ? requested : 'index';
  $('#headline').textContent = content[key][0];
  $('#copy').textContent = content[key][1];
  $$('#section button').forEach((b) => {
    if (b.dataset.page === key) b.setAttribute('aria-current', 'page');
    else b.removeAttribute('aria-current');
  });
}
$$('#section button').forEach((b) =>
  b.addEventListener('click', () => {
    const desired = '#' + b.dataset.page;
    if (location.hash !== desired) location.hash = desired;
    draw();
  })
);
draw();
