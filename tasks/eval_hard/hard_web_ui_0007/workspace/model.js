export const clock = (n) =>
  [Math.floor(n / 60), n % 60].map((k) => String(k).padStart(2, '0')).join(':');
export function schedule(data, durations) {
  let cursor = data.start,
    slack = 0;
  const rows = [];
  for (const [id, , fixed] of data.cues) {
    if (fixed !== null && cursor >= fixed) return null;
    const start = fixed ?? cursor;
    slack += Math.max(0, start - cursor - data.gap);
    const end = start + durations[id];
    rows.push({ id, start, end });
    cursor = end + data.gap;
  }
  return { rows, slack };
}
export function parse(raw) {
  const n = Number(raw);
  return raw.trim() !== '' && Number.isInteger(n) && n >= 1 && n <= 60 ? n : null;
}
