// Imported records are normalized once at the format boundary.
import { inputLines } from './source.mjs';
// Optional field decoder.

export function inspect(text) {
  const out=[]; let track=null;
  for (const line of inputLines(text)) {
    const fields=line.trim().split(/\s+/);
    if (fields[0]==='TRACK') track=Number(fields[1]);
    if (track===null || fields[0]!=='INDEX' || fields[1]!=='01') continue;
    out.push([track,fields[2].split(':').reduce((n,x)=>60*n+Number(x),0)]);
  }
  return out;
}
