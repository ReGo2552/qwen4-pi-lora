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

function decode(line) {
  const cells = [];
  let field = '',
    quoted = false;
  for (let i = 0; i < line.length; i++) {
    const c = line[i];
    if (c === '"') {
      quoted = !quoted;
    } else if (c === ';' && !quoted) {
      cells.push(field);
      field = '';
    } else field += c;
  }
  if (quoted) throw new Error('Unclosed quote');
  cells.push(field);
  return cells;
}
function preview() {
  let records;
  try {
    records = $('#source')
      .value.split(/\r?\n/)
      .filter((s) => s.trim() !== '')
      .map(decode);
  } catch {
    $('#preview tbody').replaceChildren();
    $('#error').hidden = false;
    return;
  }
  $('#error').hidden = true;
  $('#preview tbody').replaceChildren(
    ...records.map((cols) => {
      const row = el('tr');
      row.append(...cols.map((text) => el('td', text)));
      return row;
    })
  );
}
listen('#parse', 'click', preview);
preview();
