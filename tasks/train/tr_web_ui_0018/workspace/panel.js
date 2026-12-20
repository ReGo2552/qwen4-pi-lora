'use strict';
const form = document.querySelector('form');
const status = document.getElementById('result');
function display(value) {
  status.textContent = String(value);
}
const source = form.elements.namedItem('source');
const setting = form.elements.namedItem('setting');
function render() {
  const projection = calculate(source.value, setting.value);
  display(projection);
}
form.addEventListener('submit', event => { event.preventDefault(); render(); });
form.addEventListener('reset', event => { event.preventDefault(); source.value=source.defaultValue; setting.value=setting.defaultValue; render(); });
render();
