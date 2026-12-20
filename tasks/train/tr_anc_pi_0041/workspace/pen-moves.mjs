// Imported records are normalized once at the format boundary.
import { inputLines } from './source.mjs';

export function inspect(text) {
  let x=0,y=0,length=0;
  for (const part of inputLines(text).join(';').split(';')) {
    const line=part.trim();
    if (line==='HOME') { x=0; y=0; continue; }
    const match=/^(PU|PD)\s+(-?\d+)\s*,\s*(-?\d+)$/.exec(line);
    if (!match) continue;
    const u=Number(match[2]), v=Number(match[3]);
    if (match[1]==='PD') length+=Math.abs(x-u)+Math.abs(y-v);
    if (match[1]==='PD') { x=u; y=v; }
  }
  return length;
}
