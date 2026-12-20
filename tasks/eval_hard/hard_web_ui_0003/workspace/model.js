export function initial(groups) {
  return {
    muted: [],
    tracks: Object.fromEntries(
      groups.flatMap((g) =>
        g.tracks.map(([id, n]) => [id, { n, muted: false, solo: false }])
      )
    )
  };
}
export function heard(mix, bus, id) {
  const t = mix.tracks[id],
    isolate = Object.values(mix.tracks).some((x) => x.solo && !x.muted);
  return mix.muted.includes(bus) || t.muted || (isolate && !t.solo) ? 0 : t.n;
}
export function level(raw, prev) {
  return raw.trim() === '' ? prev : Math.max(0, Math.min(100, Math.round(+raw)));
}
