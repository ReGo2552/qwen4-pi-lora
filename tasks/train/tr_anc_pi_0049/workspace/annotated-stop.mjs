import {query} from './query.mjs';

export function report(repo,input) {
  const fmt='%(objecttype) %(*objectname) %(refname:strip=2)';
  const rows=query(repo,['for-each-ref','--sort=refname','--format='+fmt,'refs/tags']).text.trimEnd();
  const names=new Map();
  for (const line of rows.split('\n')) {
    const [type,object,name]=line.split(' ');
    names.set(object,name); // last tag wins
  }
  const chain=query(repo,['rev-list','--first-parent',input.ref,'--']).text.trim().split('\n');
  for (const commit of chain) if (names.has(commit)) return names.get(commit);
  return null;
}
