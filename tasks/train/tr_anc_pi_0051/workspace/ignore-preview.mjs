import {query} from './query.mjs';

export function report(repo,input) {
  return input.paths.map(path=>{
    const r=query(repo,['check-ignore','-q','--',path],{allow:[1]});
    return r.status===0;
  });
}
