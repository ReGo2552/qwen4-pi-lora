import {query} from './query.mjs';

export function report(repo,input) {
  if (!input.paths.length) return [];
  const raw=query(repo,['check-attr','-z',input.attr,'--',...input.paths]).text;
  const parts=raw.split('\0'); parts.pop();
  const result=[];
  for (let i=0;i<parts.length;i+=3) {
    result.push({path:parts[i],value:parts[i+1]});
  }
  return result;
}
