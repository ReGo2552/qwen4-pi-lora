import { readFileSync } from 'node:fs';
import { pathToFileURL } from 'node:url';
import { cells, csv, document, fromLines, jsonLines, readDocument } from './format.mjs';
import { crossTab, differences, facets, summary } from './reports.mjs';
export function execute(req) {
  const {
    op = 'page',
    query = {},
    paging = {},
    ...args
  } = req;
  if (op === 'import') {
    return document(fromLines(args.text));
  }
  const list = readDocument(args.catalog);
  switch (op) {
    case 'page':
      return list.page(query, paging);
    case 'search':
      return list.search(query);
    case 'locate':
      return list.locate(args.id, query);
    case 'summary':
      return summary(list, query);
    case 'facets':
      return facets(list, query);
    case 'table':
      return crossTab(list, args.field, query);
    case 'csv':
      return csv(list, query);
    case 'cells':
      return cells(list, query, args.columns);
    case 'lines':
      return jsonLines(list, query);
    case 'changes':
      {
        const original = list.fork();
        list.batch(args.changes);
        return {
          catalog: document(list),
          changes: differences(original, list)
        };
      }
    default:
      throw new Error('unknown operation ' + op);
  }
}
if (process.argv[1] && pathToFileURL(process.argv[1]).href === import.meta.url) {
  try {
    const input = JSON.parse(readFileSync(0, 'utf8'));
    const value = execute(input);
    process.stdout.write(typeof value === 'string' ? value : JSON.stringify(value) + '\n');
  } catch (err) {
    process.stderr.write(err.message + '\n');
    process.exitCode = 1;
  }
}
