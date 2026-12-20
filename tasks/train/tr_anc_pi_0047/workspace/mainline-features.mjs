import {query} from './query.mjs';

export function report(repo,input) {
  const range=input.base+'..'+input.tip;
  const rows=query(repo,['log','--reverse','--format=%s',range,'--']).text.split('\n');
  return rows.filter(s=>s.startsWith('feat: ')).map(s=>s.slice(6));
}
