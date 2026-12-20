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

const drafts = [{ term: '', meaning: '' }];
function draw() {
  $('#pairs').replaceChildren(
    ...drafts.map((pair, i) => {
      const li = el('li');
      for (const col of ['term', 'meaning']) {
        const label = el('label', col),
          field = el('input');
        field.dataset.col = col;
        field.value = pair[col];
        field.addEventListener('change', () => {
          drafts[0][col] = field.value;
        });
        label.append(field);
        li.append(label);
      }
      const remove = el('button', 'Remove');
      remove.dataset.remove = '';
      remove.addEventListener('click', () => {
        drafts.splice(i, 1);
        draw();
      });
      li.append(remove);
      return li;
    })
  );
}
listen('#add', 'click', () => {
  drafts.push({ term: '', meaning: '' });
  draw();
});
listen('#export', 'click', () => {
  $('#result').value = drafts
    .map((p) => [p.term.trim(), p.meaning.trim()])
    .filter((p) => p.every(Boolean))
    .map((p) => p.join('\t'))
    .join('\n');
});
draw();
