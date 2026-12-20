export function derive(seed, goals) {
  const dict = new Map(seed.units.map((x) => [x[0], x])),
    found = new Set();
  function visit(id) {
    if (found.has(id)) return;
    found.add(id);
    for (const dep of dict.get(id)[2]) found.add(dep);
  }
  goals.forEach(visit);
  const rows = seed.units.filter(([id]) => found.has(id));
  return { rows, hours: rows.reduce((s, x) => s + x[1], 0) };
}
export function change(seed, prior, id) {
  const next = prior.includes(id) ? prior.filter((x) => x !== id) : [...prior, id];
  return next.reduce((s, k) => s + seed.units.find((x) => x[0] === k)[1], 0) > seed.limit
    ? null
    : next;
}
