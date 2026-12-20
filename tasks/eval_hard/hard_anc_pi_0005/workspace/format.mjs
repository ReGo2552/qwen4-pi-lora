import { entryCells, fields } from './entries.mjs';
import { Listing } from './catalog.mjs';
export function readDocument(doc) {
  fields(doc, ['version', 'entries'], 'document');
  if (doc.version !== 1 || !Array.isArray(doc.entries)) {
    throw new TypeError('invalid catalog document');
  }
  return new Listing(doc.entries);
}
export function document(list) {
  return {
    version: 1,
    entries: list.entries()
  };
}
export function jsonLines(list, query = {}) {
  return list.search(query).map(x => JSON.stringify(x) + '\n').join('');
}
export function fromLines(s) {
  const entries = [];
  for (const [i, line] of s.split(/\r?\n/).entries()) {
    if (!line.trim()) {
      continue;
    }
    try {
      entries.push(JSON.parse(line));
    } catch (e) {
      throw new Error('line ' + (i + 1) + ': ' + e.message);
    }
  }
  return new Listing(entries);
}
export function escapeCSV(x) {
  if (x === null) {
    return '';
  }
  const s = String(x);
  return /[,"\r\n]/.test(s) ? '"' + s.replaceAll('"', '""') + '"' : s;
}
export function csv(list, query = {}) {
  const header = ['id', 'title', 'year', 'rating', 'section', 'status', 'tags', 'note'];
  const records = [header, ...list.search(query).map(entryCells)];
  return records.map(row => row.map(escapeCSV).join(',') + '\n').join('');
}
export function cells(list, query = {}, choose = ['id', 'title']) {
  const allowed = ['id', 'title', 'year', 'rating', 'section', 'status', 'tags', 'note'];
  if (!Array.isArray(choose) || new Set(choose).size !== choose.length || choose.some(k => !allowed.includes(k))) {
    throw new TypeError('invalid column selection');
  }
  return {
    columns: [...choose],
    rows: list.search(query).map(x => choose.map(k => k === 'tags' ? x.tags.join(';') : x[k]))
  };
}
