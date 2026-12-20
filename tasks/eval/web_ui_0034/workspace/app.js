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

const materials = [
  ['chalk', 'Chalk', 6],
  ['paper', 'Card sheets', 10],
  ['pin', 'Binder pins', 4]
];
function update() {
  let packs = 0,
    actual = 0,
    need = 0;
  for (const [sku, , size] of materials) {
    const qty = Math.max(0, Math.floor(+$('#items [data-sku="' + sku + '"]').value));
    const boxes = Math.round(qty / size);
    packs += boxes;
    actual += boxes * size;
    need += qty;
  }
  $('#packs').textContent = packs;
  $('#actual').textContent = actual;
  $('#spare').textContent = actual - need;
}
for (const [sku, name, size] of materials) {
  const row = el('li'),
    label = el('label', name + ' (' + size + ' per pack)'),
    field = el('input');
  field.type = 'number';
  field.min = '0';
  field.step = '1';
  field.value = '0';
  field.dataset.sku = sku;
  field.addEventListener('input', update);
  label.append(field);
  row.append(label);
  $('#items').append(row);
}
update();
