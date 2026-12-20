import { seed } from './data.js';
import * as M from './model.js';
import { $, all, el, put, load, save } from './ui.js';
const marks = load({});
put(
  '#label',
  seed.labels.map((k) => el('option', { value: k }, k))
);
function show() {
  const k = $('#label').value,
    m = marks[k];
  $('#start').value = m ? m[0] : $('#start').value;
  $('#end').value = m ? m[1] : $('#end').value;
  $('#erase').disabled = !m;
}
function draw() {
  put(
    '#line',
    M.split(seed.text, marks).map((r) => el('span', { 'data-tags': r.tags }, r.s))
  );
  put(
    '#layers',
    seed.labels.filter((k) => marks[k]).map((k) => el('button', { 'data-label': k }, k))
  );
  show();
}
$('#label').onchange = show;
$('#paint').onclick = () => {
  const a = $('#start').value,
    b = $('#end').value;
  if (!M.valid(a, b, seed.text.length)) {
    $('#notice').textContent = 'range';
    return;
  }
  marks[$('#label').value] = [+a, +b];
  save(marks);
  $('#notice').textContent = '';
  draw();
};
$('#erase').onclick = () => {
  delete marks[$('#label').value];
  save(marks);
  $('#notice').textContent = '';
  draw();
};
$('#layers').onclick = (e) => {
  const b = e.target.closest('button');
  if (!b) return;
  $('#label').value = b.dataset.label;
  show();
  $('#start').focus();
};
draw();
