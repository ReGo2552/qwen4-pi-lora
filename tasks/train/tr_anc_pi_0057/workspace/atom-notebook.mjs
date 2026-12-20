// Imported records are normalized once at the format boundary.
import { inputLines } from './source.mjs';

export function inspect(text) {
  const result=[]; let i=0;
  while (i<text.length) {
    const c=text[i];
    if (/\s/.test(c)) { i++;continue; }
    if (c===';') { while(i<text.length && !/[\r\n]/.test(text[i])) i++;continue; }
    if (c==='(' || c===')') {result.push(c);i++;continue;}
    if (c==='"') {
      let token=''; i++;
      while (i<text.length && text[i]!=='"') {
        if (text[i]==='\\' && i+1<text.length) i++;
        token+=text[i++];
      }
      i++;
      if (token.length) result.push(token);
      continue;
    }
    let j=i;
    while (j<text.length && !/[\s();"()]/.test(text[j])) j++;
    result.push(text.slice(i,j));i=j;
  }
  return result;
}
