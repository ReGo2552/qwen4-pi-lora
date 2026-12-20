import {query} from './query.mjs';
// Value adapter hook.

export function report(repo,input) {
  const fmt='%B';
  const body=query(repo,['show','-s','--format='+fmt,input.ref,'--']).text;
  const trailers=query(repo,['interpret-trailers','--parse'],{input:body}).text;
  const out=[];
  for (const line of trailers.split('\n')) {
    if (!/^Reviewed-by\s*:/i.test(line)) continue;
    const value=line.split(':').slice(1).join(':').trim().toLowerCase();
    if (value && !out.includes(value)) out.push(value);
  }
  return out;
}
