import { seed } from './data.js';
import * as M from './model.js';
import { $, all, el, put, load, save } from './ui.js';
let stored = load({}),
  draft = { ...stored };
function draw() {
  put(
    '#modes',
    seed.nodes.map(([id]) => {
      const box = el('div', { 'data-node': id }),
        sel = el('select', { 'aria-label': id });
      for (const v of ['inherit', 'on', 'off']) sel.append(el('option', { value: v }, v));
      sel.value = draft[id] ?? 'inherit';
      const r = M.resolve(seed, draft, id);
      box.append(
        el('strong', {}, id + ' '),
        sel,
        el('span', { 'data-effective': '' }, r.value),
        el('span', { 'data-origin': '' }, r.origin)
      );
      return box;
    })
  );
  const [dirty, impact] = M.delta(seed, stored, draft);
  $('#dirty').textContent = dirty;
  $('#impact').textContent = impact;
  $('#apply').disabled = $('#cancel').disabled = !dirty;
}
$('#modes').onchange = (e) => {
  const id = e.target.closest('[data-node]').dataset.node;
  draft[id] = e.target.value;
  draw();
  $('[data-node="' + id + '"] select').focus();
};
$('#apply').onclick = () => {
  stored = draft;
  save(stored);
  draw();
};
$('#cancel').onclick = () => {
  draft = { ...stored };
  draw();
};
draw();
