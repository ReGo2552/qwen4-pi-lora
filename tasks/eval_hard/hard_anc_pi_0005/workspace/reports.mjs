import { cmp } from './entries.mjs';
export function counts(rows, get) {
  const counts = new Map();
  for (const row of rows) {
    const val = get(row);
    const all = Array.isArray(val) ? val : [val];
    for (const key of all) {
      counts.set(key, 1 + (counts.get(key) ?? 0));
    }
  }
  return [...counts].sort((a, b) => b[1] - a[1] || (a[0] === null ? 1 : b[0] === null ? -1 : cmp(a[0], b[0]))).map(([name, count]) => ({
    name,
    count
  }));
}
export function facets(list, input = {}) {
  const rows = list.search(input);
  return {
    total: rows.length,
    statuses: counts(rows, x => x.status),
    sections: counts(rows, x => x.section?.trim().toLowerCase() ?? null),
    tags: counts(rows, x => x.tags),
    years: counts(rows, x => x.year)
  };
}
export function summary(list, input = {}) {
  const rows = list.search(input);
  let oldest = null,
    newest = null,
    ratings = 0,
    rated = 0;
  for (const r of rows) {
    if (r.year !== null) {
      oldest = oldest === null ? r.year : Math.min(oldest, r.year);
      newest = newest === null ? r.year : Math.max(newest, r.year);
    }
    if (r.rating !== null) {
      ratings += r.rating;
      rated++;
    }
  }
  return {
    total: rows.length,
    oldest,
    newest,
    rated,
    average: rated ? ratings / rated : null
  };
}
export function crossTab(list, field, input = {}) {
  if (!['status', 'section', 'year'].includes(field)) {
    throw new TypeError('unknown grouping');
  }
  const rows = list.search(input),
    groups = new Map();
  for (const r of rows) {
    const key = field === 'section' ? r.section?.trim().toLowerCase() ?? null : r[field];
    let group = groups.get(key);
    if (!group) {
      group = {
        key,
        count: 0,
        tagged: 0,
        rated: 0,
        totalRating: 0
      };
      groups.set(key, group);
    }
    group.count++;
    if (r.tags.length) {
      group.tagged++;
    }
    if (r.rating !== null) {
      group.rated++;
      group.totalRating += r.rating;
    }
  }
  return [...groups.values()].sort((a, b) => a.key === null ? 1 : b.key === null ? -1 : cmp(a.key, b.key)).map(x => ({
    key: x.key,
    count: x.count,
    tagged: x.tagged,
    average: x.rated ? x.totalRating / x.rated : null
  }));
}
export function differences(before, after) {
  const a = new Map(before.entries().map(x => [x.id, x])),
    b = new Map(after.entries().map(x => [x.id, x]));
  const keys = [...new Set([...a.keys(), ...b.keys()])].sort(cmp),
    changes = [];
  for (const id of keys) {
    if (!a.has(id)) {
      changes.push({
        id,
        type: 'added'
      });
      continue;
    }
    if (!b.has(id)) {
      changes.push({
        id,
        type: 'removed'
      });
      continue;
    }
    const left = a.get(id),
      right = b.get(id);
    const fields = Object.keys(left).filter(k => JSON.stringify(left[k]) !== JSON.stringify(right[k]));
    if (fields.length) {
      changes.push({
        id,
        type: 'changed',
        fields
      });
    }
  }
  return changes;
}
