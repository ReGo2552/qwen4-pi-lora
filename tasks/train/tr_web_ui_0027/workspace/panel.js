'use strict';
const form = document.querySelector('form');
const status = document.getElementById('result');
function display(value) {
  status.textContent = String(value);
}
const board = document.getElementById('board');
const setting = document.getElementById('setting');
const size = 4;
const lamps = Array(size * size).fill(false);
function render() {
  board.querySelectorAll('button').forEach((button, index) => {
    button.setAttribute('aria-pressed', String(lamps[index]));
  });
  const marked = lamps.flatMap((on, index) => on ? [index] : []);
  display(calculate(marked, setting.value));
}
for (let index = 0; index < lamps.length; index++) {
  const button = document.createElement('button');
  button.type = 'button';
  button.dataset.cell = String(index);
  const position = String.fromCharCode(65 + (index % size)) + (1 + Math.floor(index / size));
  button.textContent = position;
  button.setAttribute('aria-label', position);
  button.addEventListener('click', () => { lamps[index] = !lamps[index]; render(); });
  board.append(button);
}
form.addEventListener('submit', event => { event.preventDefault(); render(); });
setting.addEventListener('input', render);
form.addEventListener('reset', event => { event.preventDefault(); lamps.fill(false); setting.value=setting.defaultValue; render(); });
render();

setting.addEventListener('keydown', event => {
  if (!['ArrowLeft', 'ArrowRight'].includes(event.key)) return;
  event.preventDefault();
  const beat = Number(setting.value) || 1;
  const delta = event.key === 'ArrowRight' ? -1 : 1;
  setting.value = String(((beat - 1 + delta + 4) % 4) + 1);
  render();
});
