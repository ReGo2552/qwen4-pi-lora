import {query} from './query.mjs';

export function report(repo,input) {
  return input.revs.map(rev=>{
    const r=query(repo,['notes','show',rev],{allow:[1]});
    if (r.status!==0) return null;
    return r.text.replace(/\n$/,'');
  });
}
