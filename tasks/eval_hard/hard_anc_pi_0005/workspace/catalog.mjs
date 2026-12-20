import { cmp, copyEntry, fields, mergeEntry, normalizeEntry, text } from './entries.mjs';
import { matches, normalizeQuery, sortRows, tuple } from './query.mjs';
import { seek } from './paging.mjs';
export class Listing {
  constructor(rows = []) {
    this.items = new Map();
    for (const row of rows) {
      this.add(row);
    }
  }
  add(input) {
    const row = normalizeEntry(input);
    if (this.items.has(row.id)) {
      throw new Error('duplicate entry ' + row.id);
    }
    this.items.set(row.id, row);
    return copyEntry(row);
  }
  get(id) {
    const row = this.items.get(id);
    return row ? copyEntry(row) : null;
  }
  update(id, delta) {
    const old = this.items.get(id);
    if (!old) {
      throw new Error('unknown entry ' + id);
    }
    const row = mergeEntry(old, delta);
    this.items.set(id, row);
    return copyEntry(row);
  }
  remove(id) {
    text(id, 'id');
    const v = this.get(id);
    this.items.delete(id);
    return v;
  }
  entries() {
    return [...this.items.values()].sort((a, b) => cmp(a.id, b.id)).map(copyEntry);
  }
  ordered(q) {
    const rows = [];
    for (const r of this.items.values()) {
      if (matches(r, q)) {
        rows.push(r);
      }
    }
    return sortRows(rows, q);
  }
  search(input = {}) {
    const q = normalizeQuery(input);
    return this.ordered(q).map(x => copyEntry(x.row));
  }
  page(input = {}, opts = {}) {
    const q = normalizeQuery(input);
    const p = seek(this.ordered(q), q, opts);
    return {
      items: p.items.map(copyEntry),
      next: p.next,
      prev: p.prev,
      total: p.items.length
    };
  }
  locate(id, input = {}) {
    const q = normalizeQuery(input);
    const entries = this.ordered(q);
    const n = entries.findIndex(x => x.row.id === id);
    if (n < 0) {
      return null;
    }
    const x = entries[n];
    return {
      index: n,
      total: entries.length,
      id,
      key: tuple(x.row, q),
      previous: n ? entries[n - 1].row.id : null,
      next: n + 1 < entries.length ? entries[n + 1].row.id : null
    };
  }
  fork() {
    return new Listing(this.entries());
  }
  apply(change) {
    switch (change?.op) {
      case 'add':
        fields(change, ['op', 'entry'], 'add');
        return this.add(change.entry);
      case 'update':
        fields(change, ['op', 'id', 'changes'], 'update');
        return this.update(change.id, change.changes);
      case 'remove':
        fields(change, ['op', 'id'], 'remove');
        return this.remove(change.id);
      default:
        throw new Error('unknown operation');
    }
  }
  batch(changes) {
    if (!Array.isArray(changes)) {
      throw new TypeError('changes must be an array');
    }
    const next = this.fork();
    const results = changes.map(x => next.apply(x));
    this.items = next.items;
    return results;
  }
}
