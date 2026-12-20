import { seed } from './data.js';
import * as M from './model.js';
import { $, all, el, put, load, save } from './ui.js';
const base = M.initial(seed);
let { mix, snapshot } = load({ mix: base, snapshot: null });
function commit() {
  save({ mix, snapshot });
  draw();
}
function draw() {
  let sum = 0;
  put(
    '#buses',
    seed.map((g) =>
      el('button', { 'data-bus': g.id, 'aria-pressed': mix.muted.includes(g.id) }, g.id)
    )
  );
  put(
    '#tracks',
    seed.flatMap((g) =>
      g.tracks.map(([id]) => {
        const r = el('div', { 'data-track': id });
        const t = mix.tracks[id],
          h = M.heard(mix, g.id, id);
        sum += h;
        const level = el('input', { type: 'number', 'aria-label': id + ' level' });
        level.value = t.n;
        r.append(
          el('strong', {}, id + ' '),
          level,
          ...['mute', 'solo'].map((op) =>
            el(
              'button',
              { 'data-do': op, 'aria-pressed': op === 'mute' ? t.muted : t.solo },
              op
            )
          ),
          el('output', {}, h)
        );
        return r;
      })
    )
  );
  $('#total').textContent = sum;
  $('#recall').disabled = !snapshot;
}
$('#tracks').onchange = (e) => {
  const r = e.target.closest('[data-track]');
  if (!r || e.target.tagName !== 'INPUT') return;
  const t = mix.tracks[r.dataset.track];
  t.n = M.level(e.target.value, t.n);
  commit();
};
$('#tracks').onclick = (e) => {
  const op = e.target.dataset.do;
  if (!op) return;
  const t = mix.tracks[e.target.closest('[data-track]').dataset.track];
  const k = op === 'mute' ? 'muted' : 'solo';
  t[k] = !t[k];
  commit();
};
$('#buses').onclick = (e) => {
  const id = e.target.dataset.bus;
  if (!id) return;
  mix.muted = mix.muted.includes(id)
    ? mix.muted.filter((x) => x !== id)
    : [...mix.muted, id];
  commit();
};
$('#store').onclick = () => {
  snapshot = mix;
  commit();
};
$('#recall').onclick = () => {
  mix = snapshot;
  commit();
};
draw();
