import { seed } from './data.js';
import * as M from './model.js';
import { $, all, el, put, load, save } from './ui.js';
const reviewed = new Set(load([]));
let current = null;
for (const s of ['#left', '#right'])
  put(
    s,
    Object.keys(seed).map((id) => el('option', { value: id }, id))
  );
$('#right').value = 'B';
function draw() {
  const a = $('#left').value,
    b = $('#right').value;
  const rows = M.compare(seed, a, b).filter(
    (r) => !$('#diff').checked || r.kind !== 'same'
  );
  if (!rows.some((r) => r.key === current)) current = rows[0]?.key ?? null;
  put(
    '#changes',
    rows.map((r) =>
      el(
        'button',
        {
          'data-key': r.key,
          'data-kind': r.kind,
          'aria-pressed': reviewed.has(M.slot(a, b, r.key))
        },
        r.key + ' ' + r.kind
      )
    )
  );
  const row = rows.find((r) => r.key === current);
  $('#detail').textContent = row
    ? row.key + ': ' + (row.before ?? '∅') + ' → ' + (row.after ?? '∅')
    : '';
  $('#review').disabled = !row;
}
$('#changes').onclick = (e) => {
  const b = e.target.closest('button');
  if (!b) return;
  current = b.dataset.key;
  draw();
};
for (const s of ['#left', '#right'])
  $(s).onchange = () => {
    current = null;
    draw();
  };
$('#diff').onchange = draw;
$('#review').onclick = () => {
  const k = M.slot($('#left').value, $('#right').value, current);
  if (reviewed.has(k)) reviewed.delete(k);
  else reviewed.add(k);
  save([...reviewed]);
  draw();
  $('[data-key="' + current + '"]').focus();
};
draw();
