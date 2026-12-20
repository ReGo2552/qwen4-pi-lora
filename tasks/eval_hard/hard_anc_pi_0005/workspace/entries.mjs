export function object(x, label) {
  if (!x || typeof x !== 'object' || Array.isArray(x)) {
    throw new TypeError(label + ' must be an object');
  }
  return x;
}
export function fields(x, valid, label) {
  object(x, label);
  for (const field of Object.keys(x)) {
    if (!valid.includes(field)) {
      throw new TypeError('unknown ' + label + ' field: ' + field);
    }
  }
}
export function text(x, label) {
  if (typeof x !== 'string' || x.trim() === '') {
    throw new TypeError('invalid ' + label);
  }
  return x;
}
export function num(x, lo, hi, label) {
  if (!Number.isFinite(x) || x < lo || x > hi) {
    throw new RangeError('invalid ' + label);
  }
  return x;
}
export function clean(s) {
  return s === null ? null : s.trim().toLowerCase();
}
export function cmp(a, b) {
  return a < b ? -1 : a > b ? 1 : 0;
}
export function tags(values) {
  if (values === undefined) {
    return [];
  }
  if (!Array.isArray(values)) {
    throw new TypeError('tags must be an array');
  }
  return [...new Set(values.map(t => clean(text(t, 'tag'))))].sort(cmp);
}
export function normalizeEntry(raw) {
  fields(raw, ['id', 'title', 'year', 'rating', 'section', 'status', 'tags', 'note'], 'entry');
  const id = text(raw.id, 'id');
  if (id !== id.trim()) {
    throw new TypeError('id cannot have leading or trailing whitespace');
  }
  const title = text(raw.title, 'title');
  const status = raw.status ?? 'listed';
  if (!['listed', 'draft', 'retired'].includes(status)) {
    throw new TypeError('invalid listing status');
  }
  let year = raw.year ?? null;
  if (year !== null) {
    num(year, 0, 9999, 'year');
    if (!Number.isInteger(year)) {
      throw new TypeError('year must be an integer');
    }
  }
  const rating = raw.rating == null ? null : num(raw.rating, 0, 5, 'rating');
  const section = raw.section == null ? null : text(raw.section, 'section');
  const note = raw.note ?? '';
  if (typeof note !== 'string') {
    throw new TypeError('note must be text');
  }
  return {
    id,
    title,
    year,
    rating,
    section,
    status,
    tags: tags(raw.tags),
    note
  };
}
export function copyEntry(row) {
  return {
    ...row,
    tags: [...row.tags]
  };
}
export function mergeEntry(old, delta) {
  fields(delta, ['title', 'year', 'rating', 'section', 'status', 'tags', 'note'], 'patch');
  return normalizeEntry({
    ...old,
    ...delta
  });
}
export function entryCells(row) {
  return [row.id, row.title, row.year, row.rating, row.section, row.status, row.tags.join(';'), row.note];
}
