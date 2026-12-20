import { seed } from './data.js';
import * as M from './model.js';
import { $, all, el, put, load, save } from './ui.js';
const ids = M.seats(seed),
  sold = new Set(load([]));
const off = () => new Set([...seed.blocked, ...sold]);
let focus = ids.find((x) => !off().has(x)),
  anchor = null,
  selection = [],
  message = '';
function draw(go = false) {
  put(
    '#seats',
    ids.map((id) => {
      const b = el(
        'button',
        {
          'data-seat': id,
          tabindex: id === focus ? 0 : -1,
          'aria-pressed': selection.includes(id) || anchor === id
        },
        id
      );
      b.disabled = off().has(id);
      return b;
    })
  );
  $('#status').textContent = message;
  $('#book').disabled = !selection.length;
  if (go && focus) $('[data-seat="' + focus + '"]').focus();
}
$('#seats').onkeydown = (e) => {
  if (!e.key.startsWith('Arrow')) return;
  e.preventDefault();
  focus = M.step(seed, e.target.dataset.seat, e.key, off());
  draw(true);
};
$('#seats').onclick = (e) => {
  const b = e.target.closest('button');
  if (!b) return;
  focus = b.dataset.seat;
  message = '';
  if (!anchor || selection.length) {
    anchor = focus;
    selection = [];
  } else {
    selection = M.interval(anchor, focus, off());
    anchor = null;
    if (!selection.length) {
      anchor = focus;
      message = 'разрыв';
    }
  }
  draw(true);
};
$('#book').onclick = () => {
  for (const id of selection) sold.add(id);
  save([...sold]);
  anchor = null;
  selection = [];
  message = '';
  focus = ids.find((x) => !off().has(x));
  draw(true);
};
draw();
