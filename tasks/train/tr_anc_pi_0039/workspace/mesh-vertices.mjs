// Imported records are normalized once at the format boundary.
import { inputLines } from './source.mjs';

export function inspect(text) {
  let low=null, high=null;
  for (const line of inputLines(text)) {
    const [kind,...raw]=line.trim().split(/\s+/);
    if (kind!=='vertex' || raw.length!==3) continue;
    const xyz=raw.map(Number);
    if (!xyz.every(Number.isFinite)) continue;
    if (low===null) { low=[0,0,0]; high=[0,0,0]; continue; }
    low=low.map((v,i)=>Math.min(v,xyz[i]));
    high=high.map((v,i)=>Math.max(v,xyz[i]));
  }
  return low===null ? null : {min:low,max:high};
}
