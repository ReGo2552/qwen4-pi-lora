import { Notebook } from './store.mjs';
import { fields } from './model.mjs';
export function writeSnapshot(book) {
  return {
    version: 1,
    stations: book.stations(),
    readings: book.all()
  };
}
export function readSnapshot(doc) {
  fields(doc, ['version', 'stations', 'readings'], 'snapshot');
  if (doc.version !== 1 || !Array.isArray(doc.stations) || !Array.isArray(doc.readings)) {
    throw new TypeError('invalid version 1 snapshot');
  }
  const book = new Notebook(doc.stations);
  const seen = new Set();
  for (const r of doc.readings) {
    if (seen.has(r.id)) {
      throw new Error('duplicate snapshot reading');
    }
    seen.add(r.id);
    book.put(r);
  }
  return book;
}
export function readChanges(text) {
  const rows = String(text).split(/\r?\n/);
  const out = [];
  for (const [i, row] of rows.entries()) {
    if (row.trim() === '') {
      continue;
    }
    try {
      out.push(JSON.parse(row));
    } catch (err) {
      throw new Error('change line ' + (i + 1) + ': ' + err.message);
    }
  }
  return out;
}
export function writeChanges(arr) {
  return arr.map(v => JSON.stringify(v) + '\n').join('');
}
export function csvCell(value) {
  const s = value === null || value === undefined ? '' : String(value);
  if (/[",\r\n]/.test(s)) {
    return '"' + s.replaceAll('"', '""') + '"';
  }
  return s;
}
export function csvTable(rows, keys) {
  if (!Array.isArray(keys) || new Set(keys).size !== keys.length) {
    throw new Error('duplicate or invalid columns');
  }
  const lines = [keys.map(csvCell).join(',')];
  for (const row of rows) {
    lines.push(keys.map(k => csvCell(row[k])).join(','));
  }
  return lines.join('\n') + '\n';
}
export function dailyCSV(book, where = {}) {
  return csvTable(book.daily(where), ['station', 'channel', 'day', 'count', 'min', 'max', 'mean', 'median']);
}
export function parseCSV(text) {
  const rows = [];
  let row = [];
  let cell = '';
  let quoted = false;
  let closed = false;
  function emitCell() {
    row.push(cell);
    cell = '';
    closed = false;
  }
  function emitRow() {
    emitCell();
    rows.push(row);
    row = [];
  }
  for (let i = 0; i < text.length; i++) {
    const ch = text[i];
    if (quoted) {
      if (ch === '"' && text[i + 1] === '"') {
        cell += '"';
        i++;
      } else if (ch === '"') {
        quoted = false;
        closed = true;
      } else {
        cell += ch;
      }
      continue;
    }
    if (ch === ',') {
      emitCell();
      continue;
    }
    if (ch === '\n' || ch === '\r') {
      if (ch === '\r' && text[i + 1] === '\n') {
        i++;
      }
      emitRow();
      continue;
    }
    if (closed) {
      throw new Error('unexpected character after closing quote');
    }
    if (ch === '"') {
      if (cell.length) {
        throw new Error('quote inside unquoted cell');
      }
      quoted = true;
    } else {
      cell += ch;
    }
  }
  if (quoted) {
    throw new Error('unfinished quoted cell');
  }
  if (cell.length || closed || row.length) {
    emitRow();
  }
  return rows;
}
export function readStationCSV(text) {
  const [header, ...rows] = parseCSV(text);
  if (!header) {
    throw new Error('missing station header');
  }
  const names = ['id', 'name', 'offset'];
  if (new Set(header).size !== header.length || !names.every(x => header.includes(x))) {
    throw new Error('invalid station header');
  }
  return rows.map((row, i) => {
    if (row.length !== header.length) {
      throw new Error('invalid field count on row ' + (i + 2));
    }
    const x = Object.fromEntries(header.map((k, j) => [k, row[j]]));
    if (!/^-?\d+$/.test(x.offset)) {
      throw new Error('bad offset at row ' + (i + 2));
    }
    return {
      id: x.id,
      name: x.name,
      offset: Number(x.offset)
    };
  });
}
