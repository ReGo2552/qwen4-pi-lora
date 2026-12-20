// Imported records are normalized once at the format boundary.
import { inputLines } from './source.mjs';

export function inspect(text) {
  let color=null; const runs=[];
  const pieces=text.split(/(\x1b\[[0-9;]*m)/);
  for (const piece of pieces) {
    if (!piece.length) continue;
    if (piece.startsWith('\x1b[')) {
      const codes=piece.slice(2,-1).split(';').map(Number);
      for (const code of codes.slice(-1)) {
        if (code===0 || code===39) color=null;
        if (code>=30 && code<=37) color=code;
      }
    } else {
      const last=runs.at(-1);
      if (last && last[0]===color) last[1]+=piece;
      else runs.push([color,piece]);
    }
  }
  return runs;
}
