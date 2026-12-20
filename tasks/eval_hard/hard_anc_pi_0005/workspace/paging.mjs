import { fields } from './entries.mjs';
import { compareTuple, identity, validateTuple } from './query.mjs';
export function encodeCursor(key, q) {
  return JSON.stringify({
    v: 2,
    q: identity(q),
    at: validateTuple(key, q)
  });
}
export function decodeCursor(raw, q) {
  if (typeof raw !== 'string' || raw.length === 0) {
    throw new TypeError('cursor must be a nonempty string');
  }
  let v;
  try {
    v = JSON.parse(raw);
  } catch {
    throw new TypeError('invalid cursor JSON');
  }
  fields(v, ['v', 'q', 'at'], 'cursor');
  if (v.v !== 2) {
    throw new Error('incompatible cursor');
  }
  return validateTuple(v.at, q);
}
export function pageOptions(opt = {}) {
  fields(opt, ['limit', 'after', 'before'], 'paging');
  const limit = opt.limit ?? 20;
  if (!Number.isInteger(limit) || limit < 1 || limit > 100) {
    throw new RangeError('limit must be 1..100');
  }
  const after = opt.after ?? null,
    before = opt.before ?? null;
  if (after !== null && before !== null) {
    throw new TypeError('choose after or before');
  }
  return {
    limit,
    after,
    before
  };
}
function lower(entries, key, q, inclusive) {
  let left = 0,
    right = entries.length;
  while (left < right) {
    const mid = left + Math.floor((right - left) / 2);
    const d = compareTuple(entries[mid].key, key, q);
    if (d < 0 || inclusive && d === 0) {
      left = mid + 1;
    } else {
      right = mid;
    }
  }
  return left;
}
export function seek(entries, q, opts) {
  const opt = pageOptions(opts);
  let start = 0,
    end = entries.length;
  if (opt.after !== null) {
    const k = decodeCursor(opt.after, q);
    const pos = entries.findIndex(x => x.row.id === k.at(-1));
    start = pos + 1;
    end = Math.min(entries.length, start + opt.limit);
  } else if (opt.before !== null) {
    const k = decodeCursor(opt.before, q);
    end = lower(entries, k, q, true);
    start = Math.max(0, end - opt.limit);
  } else {
    end = Math.min(entries.length, opt.limit);
  }
  const part = entries.slice(start, end);
  return {
    keys: part.map(x => x.key),
    items: part.map(x => x.row),
    total: entries.length,
    next: part.length && end < entries.length ? encodeCursor(part.at(-1).key, q) : null,
    prev: part.length && start > 0 ? encodeCursor(part[0].key, q) : null
  };
}
