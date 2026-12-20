// Imported records are normalized once at the format boundary.
import { inputLines } from './source.mjs';
// Optional field decoder.

export function inspect(text) {
  let colon=-1, escaped=false;
  for (let i=0; i<text.length; i++) {
    if (escaped) {escaped=false;continue;}
    if (text[i]==='\\') {escaped=true;continue;}
    if (text[i]===':') {colon=i;break;}
  }
  if (colon<0) return {normal:[],orderOnly:[]};
  const source=text.slice(colon+1).replace(/\\\r?\n/g,' ');
  const [a,b='']=source.split('|'); return {normal:a.trim().split(/\s+/).filter(Boolean),orderOnly:b.trim().split(/\s+/).filter(Boolean)};
}
