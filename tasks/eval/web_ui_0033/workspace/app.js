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

const series = {
  early: [
    ['A', -8],
    ['B', 4],
    ['C', 0]
  ],
  late: [
    ['D', 3],
    ['E', -6],
    ['F', 12]
  ]
};
function render() {
  const data = series[$('#period').value],
    max = Math.max(1, ...data.map(([, v]) => v));
  $('#plot').replaceChildren(
    ...data.map(([name, value]) => {
      const row = el('article'),
        label = el('span', name + ': ' + value);
      label.className = 'reading';
      const track = el('div'),
        bar = el('i');
      track.className = 'track';
      bar.className = 'bar';
      const span = (50 * Math.abs(value)) / max;
      bar.style.width = span + '%';
      bar.style.left = 50 + '%';
      track.append(bar);
      row.append(label, track);
      return row;
    })
  );
}
listen('#period', 'change', render);
render();
