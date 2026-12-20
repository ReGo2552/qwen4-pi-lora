import { seed } from './data.js';
import * as M from './model.js';
import { $, all, el, put, load, save } from './ui.js';
let now = load(Object.fromEntries(seed.cues.map(([k, d]) => [k, d]))),
  past = [],
  future = [];
function draw() {
  const { rows, slack } = M.schedule(seed, now);
  put(
    '#rundown',
    rows.map((r) => {
      const box = el('div', { 'data-cue': r.id });
      const inp = el('input', { type: 'number', 'aria-label': r.id + ' minutes' });
      inp.value = now[r.id];
      box.append(
        el('strong', {}, r.id),
        inp,
        el('span', { 'data-start': '' }, M.clock(r.start)),
        document.createTextNode(' – '),
        el('span', { 'data-end': '' }, M.clock(r.end))
      );
      return box;
    })
  );
  $('#slack').textContent = slack;
  $('#undo').disabled = !past.length;
  $('#redo').disabled = !future.length;
}
function edit(inp) {
  const id = inp.closest('[data-cue]').dataset.cue,
    n = M.parse(inp.value),
    candidate = { ...now, [id]: n };
  let note = '';
  if (n === null) note = 'invalid';
  else if (!M.schedule(seed, candidate)) note = 'collision';
  else if (n !== now[id]) {
    past.push(now);
    now = candidate;
    save(now);
  }
  $('#notice').textContent = note;
  draw();
  $('[data-cue="' + id + '"] input').focus();
}
$('#rundown').onchange = (e) => edit(e.target);
$('#rundown').onkeydown = (e) => {
  if (e.key === 'Enter') {
    e.preventDefault();
    edit(e.target);
  }
};
$('#undo').onclick = () => {
  future.push(now);
  now = past.pop();
  save(now);
  $('#notice').textContent = '';
  draw();
};
$('#redo').onclick = () => {
  past.push(now);
  now = future.pop();
  save(now);
  $('#notice').textContent = '';
  draw();
};
draw();
