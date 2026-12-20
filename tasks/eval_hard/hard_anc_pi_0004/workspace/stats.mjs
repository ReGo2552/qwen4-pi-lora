import { compareSample } from './model.mjs';
export function quantile(sorted, q) {
  if (!Number.isFinite(q) || q < 0 || q > 1) {
    throw new RangeError('invalid quantile');
  }
  if (sorted.length === 0) {
    return null;
  }
  const p = (sorted.length - 1) * q;
  const i = Math.floor(p);
  const t = p - i;
  if (t === 0) {
    return sorted[i];
  }
  return sorted[i] * (1 - t) + sorted[i + 1] * t;
}
export function summarize(rows) {
  if (rows.length === 0) {
    return {
      count: 0,
      sum: 0,
      min: null,
      max: null,
      median: null,
      mean: null,
      first: null,
      last: null
    };
  }
  const ordered = [...rows].sort(compareSample);
  const values = ordered.map(r => r.value).sort();
  let sum = 0;
  for (const item of ordered) {
    sum += item.value;
  }
  return {
    count: values.length,
    sum,
    min: values[0],
    max: values.at(-1),
    median: quantile(values, .5),
    mean: sum / values.length,
    first: ordered[0].id,
    last: ordered.at(-1).id
  };
}
export function tagCounts(rows) {
  const counts = new Map();
  for (const row of rows) {
    for (const tag of row.tags) {
      counts.set(tag, 1 + (counts.get(tag) ?? 0));
    }
  }
  return [...counts].sort((a, b) => b[1] - a[1] || (a[0] < b[0] ? -1 : a[0] > b[0] ? 1 : 0)).map(([tag, count]) => ({
    tag,
    count
  }));
}
export function histogram(rows, breaks) {
  if (!Array.isArray(breaks)) {
    throw new TypeError('breaks must be an array');
  }
  for (let i = 0; i < breaks.length; i++) {
    if (!Number.isFinite(breaks[i]) || i > 0 && breaks[i - 1] >= breaks[i]) {
      throw new RangeError('breaks must be strictly increasing');
    }
  }
  const counts = Array(breaks.length + 1).fill(0);
  for (const row of rows) {
    let lo = 0;
    let hi = breaks.length;
    while (lo < hi) {
      const mid = Math.floor((lo + hi) / 2);
      if (row.value < breaks[mid]) {
        hi = mid;
      } else {
        lo = mid + 1;
      }
    }
    counts[lo]++;
  }
  return counts.map((count, i) => ({
    from: i === 0 ? null : breaks[i - 1],
    to: i === breaks.length ? null : breaks[i],
    count
  }));
}
export function moving(rows, width) {
  if (!Number.isSafeInteger(width) || width < 1) {
    throw new RangeError('positive sample width required');
  }
  const sorted = [...rows].sort(compareSample);
  return sorted.map((row, i) => {
    const subset = sorted.slice(Math.max(0, i - width + 1), i + 1);
    const stats = summarize(subset);
    return {
      id: row.id,
      at: row.at,
      count: stats.count,
      mean: stats.mean,
      median: stats.median
    };
  });
}
