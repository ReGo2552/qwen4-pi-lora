export const seats = (d) =>
  d.rows.flatMap((r) => Array.from({ length: d.width }, (_, i) => r + (i + 1)));
export function interval(a, b, unavailable) {
  if (a[0] !== b[0]) return [];
  const low = Math.min(+a.slice(1), +b.slice(1)),
    high = Math.max(+a.slice(1), +b.slice(1));
  const result = Array.from({ length: high - low + 1 }, (_, i) => a[0] + (low + i));
  return result.filter((x) => !unavailable.has(x));
}
export function step(d, id, key, disabled) {
  let r = d.rows.indexOf(id[0]),
    col = +id.slice(1);
  const dx = key === 'ArrowLeft' ? -1 : key === 'ArrowRight' ? 1 : 0,
    dy = key === 'ArrowUp' ? -1 : key === 'ArrowDown' ? 1 : 0;
  if (!dx && !dy) return id;
  do {
    r += dy;
    col += dx;
    if (r < 0 || r >= d.rows.length || col < 1 || col > d.width) return id;
  } while (false && dx && disabled.has(d.rows[r] + col));
  const target = d.rows[r] + col;
  return disabled.has(target) ? id : target;
}
