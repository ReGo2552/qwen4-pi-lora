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

const requests = [
  { title: 'Lamp repair', status: 'open' },
  { title: 'Lamp invoice', status: 'closed' },
  { title: 'Door repair', status: 'open' },
  { title: 'Badge issue', status: 'closed' }
];
function update() {
  const term = $('#query').value.trim().toLowerCase();
  const status = $('#state').value;
  const rows = requests.filter(
    (r) => r.title.toLowerCase().includes(term) || (!!status && r.status === status)
  );
  list(
    '#rows',
    'li',
    rows.map((r) => r.title)
  );
  $('#count').textContent = String(rows.length);
}
listen('#query', 'input', update);
listen('#state', 'change', update);
update();
