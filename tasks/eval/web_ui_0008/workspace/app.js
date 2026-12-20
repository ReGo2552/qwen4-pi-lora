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

const tabs = $$('[role=tab]');
function activate(i, focus) {
  tabs.forEach((tab, k) => {
    const selected = i === k;
    tab.tabIndex = selected ? 0 : -1;
    tab.setAttribute('aria-selected', String(selected));
    $('#' + tab.getAttribute('aria-controls')).hidden = !selected;
  });
  if (focus) tabs[i].focus();
}
tabs.forEach((tab, i) => {
  tab.addEventListener('click', () => activate(i, true));
  tab.addEventListener('keydown', (e) => {
    const n = tabs.length;
    const steps = {
      ArrowLeft: Math.max(0, i - 1),
      ArrowRight: Math.min(n - 1, i + 1),
      Home: 0,
      End: n - 1
    };
    if (!(e.key in steps)) return;
    e.preventDefault();
    activate(steps[e.key], true);
  });
});
activate(0, false);
