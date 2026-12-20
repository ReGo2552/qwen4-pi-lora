import { seed } from './data.js';
import * as M from './model.js';
import { $, all, el, put, load, save } from './ui.js';
let goals = load([]);
function draw() {
  const { rows, hours } = M.derive(seed, goals);
  put(
    '#catalog',
    seed.units.map(([id, n]) =>
      el(
        'button',
        { 'data-id': id, 'aria-pressed': rows.some((x) => x[0] === id) },
        id + ' (' + n + ')'
      )
    )
  );
  put(
    '#plan',
    rows.map(([id]) =>
      el(
        'li',
        { 'data-unit': id, 'data-source': goals.includes(id) ? 'explicit' : 'required' },
        id
      )
    )
  );
  $('#hours').textContent = hours;
}
$('#catalog').onclick = (e) => {
  const b = e.target.closest('button');
  if (!b) return;
  const id = b.dataset.id,
    n = M.change(seed, goals, id);
  if (n === null) {
    $('#status').textContent = 'лимит';
  } else {
    goals = n;
    save(goals);
    $('#status').textContent = '';
  }
  draw();
  $('[data-id="' + id + '"]').focus();
};
draw();
