import { clean, cmp, fields, num, tags, text } from './entries.mjs';
export const SORT_FIELDS = ['title', 'section', 'year', 'rating'];
function sortClause(x) {
  fields(x, ['field', 'dir'], 'sort');
  if (!SORT_FIELDS.includes(x.field)) {
    throw new TypeError('unsupported sort field ' + x.field);
  }
  const dir = x.dir ?? 'asc';
  if (dir !== 'asc' && dir !== 'desc') {
    throw new TypeError('invalid sort direction');
  }
  return {
    field: x.field,
    dir
  };
}
function statusList(raw) {
  if (raw === undefined) {
    return [];
  }
  if (!Array.isArray(raw)) {
    throw new TypeError('statuses must be an array');
  }
  const xs = [...new Set(raw)];
  for (const s of xs) {
    if (!['listed', 'draft', 'retired'].includes(s)) {
      throw new TypeError('invalid status');
    }
  }
  return xs.sort(cmp);
}
function bound(x) {
  if (x === undefined || x === null) {
    return null;
  }
  num(x, 0, 9999, 'year bound');
  if (!Number.isInteger(x)) {
    throw new TypeError('year bound must be an integer');
  }
  return x;
}
export function normalizeQuery(input = {}) {
  fields(input, ['text', 'tags', 'statuses', 'section', 'minYear', 'maxYear', 'sort'], 'query');
  const clauses = input.sort ?? [{
    field: 'title',
    dir: 'asc'
  }];
  if (!Array.isArray(clauses) || !clauses.length || clauses.length > SORT_FIELDS.length) {
    throw new TypeError('invalid ordering');
  }
  const sort = clauses.map(sortClause);
  if (new Set(sort.map(x => x.field)).size !== sort.length) {
    throw new TypeError('duplicate sort field');
  }
  if (input.text != null && typeof input.text !== 'string') {
    throw new TypeError('query text must be text');
  }
  let section = input.section ?? null;
  if (section !== null) {
    section = clean(text(section, 'section'));
  }
  const minYear = bound(input.minYear),
    maxYear = bound(input.maxYear);
  if (minYear !== null && maxYear !== null && minYear > maxYear) {
    throw new RangeError('reversed year bounds');
  }
  return {
    text: clean(input.text ?? ''),
    tags: tags(input.tags),
    statuses: statusList(input.statuses),
    section,
    minYear,
    maxYear,
    sort
  };
}
export function identity(q) {
  return JSON.stringify([q.text, q.tags, q.statuses, q.section, q.minYear, q.maxYear, q.sort.map(s => [s.field, s.dir])]);
}
export function matches(row, q) {
  if (q.statuses.length && !q.statuses.includes(row.status)) {
    return false;
  }
  if (q.section !== null && clean(row.section) !== q.section) {
    return false;
  }
  if (q.minYear !== null && (row.year === null || row.year < q.minYear)) {
    return false;
  }
  if (q.maxYear !== null && (row.year === null || row.year > q.maxYear)) {
    return false;
  }
  if (q.text && !clean(row.title).includes(q.text)) {
    return false;
  }
  for (const tag of q.tags) {
    if (!row.tags.includes(tag)) {
      return false;
    }
  }
  return true;
}
export function tuple(row, q) {
  const out = [];
  for (const {
    field
  } of q.sort) {
    const v = row[field];
    out.push(typeof v === 'string' ? clean(v) : v);
  }
  out.push(row.id);
  return out;
}
export function validateTuple(arr, q) {
  if (!Array.isArray(arr) || arr.length !== q.sort.length + 1) {
    throw new TypeError('invalid cursor tuple size');
  }
  for (let i = 0; i < q.sort.length; i++) {
    const f = q.sort[i].field,
      v = arr[i];
    if (v === null && f !== 'title') {
      continue;
    }
    if (f === 'year') {
      if (!Number.isInteger(v) || v < 0 || v > 9999) {
        throw new TypeError('invalid cursor year');
      }
    } else if (f === 'rating') {
      if (!Number.isFinite(v) || v < 0 || v > 5) {
        throw new TypeError('invalid cursor rating');
      }
    } else if (typeof v !== 'string' || !v || v !== clean(v)) {
      throw new TypeError('invalid cursor text');
    }
  }
  const id = arr.at(-1);
  if (typeof id !== 'string' || !id || id !== id.trim()) {
    throw new TypeError('invalid cursor id');
  }
  return [...arr];
}
export function compareTuple(a, b, q) {
  for (let i = 0; i < q.sort.length; i++) {
    const x = a[i],
      y = b[i];
    if (x === y) {
      continue;
    }
    if (x === null) {
      return q.sort[i].dir === "desc" ? -1 : 1;
    }
    if (y === null) {
      return q.sort[i].dir === "desc" ? 1 : -1;
    }
    const d = cmp(x, y);
    if (d !== 0) {
      return q.sort[i].dir === 'desc' ? -d : d;
    }
  }
  return 0;
}
export function sortRows(rows, q) {
  return rows.map(row => ({
    row,
    key: tuple(row, q)
  })).sort((a, b) => compareTuple(a.key, b.key, q));
}
