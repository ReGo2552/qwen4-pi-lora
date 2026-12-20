import { seed } from './data.js';
import * as M from './model.js';
import { $, all, el, put, load, save } from './ui.js';
const letters = load({});
let clue = 'H1',
  cell = seed.entries[clue][0];
function draw(go = false) {
  const squares = seed.board.flatMap((line, r) =>
    Array.from(line, (c, j) => {
      const k = r + ':' + j;
      return c === '#'
        ? el('span', { 'aria-hidden': 'true' })
        : el(
            'button',
            { 'data-cell': k, tabindex: k === cell ? 0 : -1, 'aria-label': 'Cell ' + k },
            letters[k] ?? ''
          );
    })
  );
  put('#board', squares);
  put(
    '#clues',
    Object.keys(seed.entries).map((k) =>
      el('button', { 'data-clue': k, 'aria-pressed': k === clue }, k)
    )
  );
  $('#active').textContent = clue;
  if (go) $('[data-cell="' + cell + '"]').focus();
}
$('#board').onclick = (e) => {
  const b = e.target.closest('button');
  if (!b) return;
  const k = b.dataset.cell;
  clue = M.byCell(seed.entries, k, clue, k === cell);
  cell = k;
  draw(true);
};
$('#board').onkeydown = (e) => {
  if (!e.target.dataset.cell || (!/^[a-z]$/i.test(e.key) && e.key !== 'Backspace'))
    return;
  e.preventDefault();
  cell = M.edit(seed.entries[clue], e.target.dataset.cell, letters, e.key);
  save(letters);
  draw(true);
};
$('#clues').onclick = (e) => {
  const k = e.target.dataset.clue;
  if (!k) return;
  clue = k;
  cell = seed.entries[k][0];
  draw(true);
};
draw();
