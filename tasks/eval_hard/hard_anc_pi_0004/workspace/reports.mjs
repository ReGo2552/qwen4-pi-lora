import { compare } from './model.mjs';
export function trend(book, where = {}) {
  const days = book.daily(where);
  const state = new Map();
  const out = [];
  for (const d of days) {
    const key = JSON.stringify([d.station, d.channel]);
    const prev = state.get(key);
    out.push({
      station: d.station,
      channel: d.channel,
      day: d.day,
      mean: d.mean,
      previous: prev?.day ?? null,
      delta: prev ? d.mean - prev.mean : null
    });
    state.set(key, d);
  }
  return out;
}
export function timeline(book, where = {}) {
  const rows = book.rows(where);
  const previous = new Map();
  return rows.map(s => {
    const key = JSON.stringify([s.station, s.channel]);
    const p = previous.get(key);
    previous.set(key, s);
    return {
      id: s.id,
      station: s.station,
      channel: s.channel,
      at: s.at,
      value: s.value,
      gap: p ? s.at - p.at : null,
      change: p ? s.value - p.value : null
    };
  });
}
export function coverage(book, where = {}) {
  const list = book.daily(where);
  const by = new Map();
  for (const d of list) {
    let s = by.get(d.station);
    if (!s) {
      s = {
        station: d.station,
        readings: 0,
        days: new Set(),
        channels: new Set()
      };
      by.set(d.station, s);
    }
    s.readings += d.count;
    s.days.add(d.day);
    s.channels.add(d.channel);
  }
  return [...by.values()].sort((a, b) => compare(a.station, b.station)).map(s => ({
    station: s.station,
    readings: s.readings,
    days: [...s.days].sort((a, b) => a - b),
    channels: [...s.channels].sort(compare)
  }));
}
export function gaps(book, station, channel, from, to) {
  if (!Number.isSafeInteger(from) || !Number.isSafeInteger(to) || from > to) {
    throw new RangeError('expected integer limits');
  }
  const have = book.coordinates({
    station,
    channel,
    from,
    to
  }).map(x => x.day);
  const missing = [];
  let day = from;
  for (const d of have) {
    if (day < d) {
      missing.push({
        from: day,
        to: d
      });
    }
    day = d + 1;
  }
  if (day < to) {
    missing.push({
      from: day,
      to
    });
  }
  return missing;
}
