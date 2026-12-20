import {readFileSync} from 'node:fs';
import {names,help,sample,apply} from './letterpress-rack.mjs';
const main = 'letterpress-rack';

function dispatch(args) {
  if (!args.length) return apply(main, JSON.parse(readFileSync(0,'utf8')));
  const [mode,name] = args;
  if (mode === '--list' && args.length === 1) return names();
  if (mode === '--describe' && args.length === 2) return help(name);
  if (mode === '--sample' && args.length === 2) return apply(name,sample(name));
  if (mode === '--run' && args.length === 2) {
    return apply(name,JSON.parse(readFileSync(0,'utf8')));
  }
  if (mode === '--batch' && args.length === 1) {
    const rows = JSON.parse(readFileSync(0,'utf8'));
    if (!Array.isArray(rows)) throw new Error('expected a list of {name,input}');
    return rows.map(({name,input})=>apply(name,input));
  }
  throw new Error('usage: --list | --describe OP | --sample OP | --run OP | --batch');
}

try {
  console.log(JSON.stringify(dispatch(process.argv.slice(2))));
} catch (err) {
  console.error(err.message);
  process.exitCode = 2;
}
