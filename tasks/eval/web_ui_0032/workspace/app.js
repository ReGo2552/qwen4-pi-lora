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

const slots = [
  ['09:00', '10:00'],
  ['13:15', '14:00']
];
function render() {
  list(
    '#slots',
    'li',
    slots.map(([a, b]) => a + '–' + b)
  );
}
listen('#reserve', 'submit', (e) => {
  e.preventDefault();
  const a = $('#from').value,
    b = $('#until').value;
  if (!a || !b || a >= b) {
    $('#message').textContent = 'Invalid time';
    return;
  }
  if (slots.some(([l, r]) => a <= r && l <= b)) {
    $('#message').textContent = 'Conflict';
    return;
  }
  slots.push([a, b]);
  slots.sort((x, y) => x[0].localeCompare(y[0]));
  $('#message').textContent = 'Booked';
  render();
});
render();
