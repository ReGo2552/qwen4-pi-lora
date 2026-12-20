import { readFileSync } from 'node:fs';
import { pathToFileURL } from 'node:url';
import { readSnapshot, writeSnapshot, dailyCSV, readChanges, readStationCSV } from './files.mjs';
import { coverage, trend, timeline, gaps } from './reports.mjs';
import { Notebook } from './store.mjs';
export function execute(input) {
  const {
    op = 'summary',
    where = {},
    snapshot,
    ...params
  } = input;
  if (op === 'new') {
    return writeSnapshot(new Notebook(readStationCSV(params.csv)));
  }
  const book = readSnapshot(snapshot);
  switch (op) {
    case 'summary':
      return book.summary(where);
    case 'daily':
      return book.daily(where);
    case 'rows':
      return book.rows(where);
    case 'csv':
      return dailyCSV(book, where);
    case 'coordinates':
      return book.coordinates(where);
    case 'tags':
      return book.tags(where);
    case 'rolling':
      return book.rolling(params.width, where);
    case 'hist':
      return book.hist(params.breaks, where);
    case 'timeline':
      return timeline(book, where);
    case 'trend':
      return trend(book, where);
    case 'coverage':
      return coverage(book, where);
    case 'gaps':
      return gaps(book, where.station, where.channel, where.from, where.to);
    case 'batch':
      book.batch(params.ndjson === undefined ? params.changes : readChanges(params.ndjson));
      return writeSnapshot(book);
    default:
      throw new Error('unknown report ' + op);
  }
}
if (process.argv[1] && pathToFileURL(process.argv[1]).href === import.meta.url) {
  try {
    const request = JSON.parse(readFileSync(0, 'utf8'));
    const result = execute(request);
    process.stdout.write(typeof result === 'string' ? result : JSON.stringify(result) + '\n');
  } catch (err) {
    process.stderr.write(err.message + '\n');
    process.exitCode = 1;
  }
}
