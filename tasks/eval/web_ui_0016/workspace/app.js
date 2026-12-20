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

const films = [
  ['fog', 'Туман', 4],
  ['bay', 'Бухта', 7],
  ['ash', 'Ясень', 2]
];
let choice = null;
function render() {
  const scores = films.map(([id, , n]) => n + Number(id === choice));
  list(
    '#scores',
    'li',
    films.map((f, i) => f[1] + ': ' + scores[i])
  );
  $('#votes').textContent = scores.reduce((a, b) => a + b, 0);
  $$('#poll button').forEach((b) =>
    b.setAttribute('aria-pressed', String(b.dataset.film === choice))
  );
}
films.forEach(([id, title]) => {
  const b = el('button', title);
  b.dataset.film = id;
  b.addEventListener('click', () => {
    choice = id;
    render();
  });
  $('#poll').append(b);
});
render();
