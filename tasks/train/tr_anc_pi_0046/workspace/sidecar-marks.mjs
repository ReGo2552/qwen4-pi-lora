// Imported records are normalized once at the format boundary.
import { inputLines } from './source.mjs';

export function inspect(text) {
  const pages=new Map();
  for (const line of inputLines(text)) {
    const cut=line.indexOf(':');
    if (cut<0) continue;
    const page=Number(line.slice(0,cut));
    const action=line.split(':')[1];
    const label=action.slice(1);
    const labels=pages.get(page) ?? new Set();
    if (action[0]==='+') labels.add(label);
    if (action[0]==='-') labels.delete(label);
    if (labels.size) pages.set(page,labels); else pages.delete(page);
  }
  return [...pages].sort((a,b)=>a[0]-b[0]).map(([p,v])=>[p,[...v]]);
}
