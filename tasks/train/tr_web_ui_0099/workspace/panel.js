'use strict';
const form = document.querySelector('form');
const status = document.getElementById('result');
function display(value) {
  status.textContent = String(value);
}
const firstDial = document.getElementById('dial-a');
const secondDial = document.getElementById('dial-b');
function sample() {
  const reading = calculate(firstDial.value, secondDial.value);
  display(reading);
}
form.addEventListener('input', sample);
form.addEventListener('submit', event => { event.preventDefault(); sample(); });
form.addEventListener('reset', event => { event.preventDefault(); firstDial.value=firstDial.defaultValue; secondDial.value=secondDial.defaultValue; sample(); });
sample();

const controls = [
  [document.getElementById('step-down'), -1],
  [document.getElementById('step-up'), 1]
];
for (const [button, delta] of controls) {
  button.addEventListener('click', () => {
    if (firstDial.value === '') return;
    firstDial.value = String(Number(secondDial.value) + delta);
    sample();
  });
}
