// Imported records are normalized once at the format boundary.
import { inputLines } from './source.mjs';

export function inspect(text) {
  const lines=inputLines(text);
  if (lines.at(-1)==='') lines.pop();
  return lines.map(line=>{
    let x=0;
    const cells=[];
    for (const c of line) {
      if (c==='\b') { cells.pop(); x=cells.length; continue; }
      cells[x++]=c;
    }
    return cells.join('');
  });
}
