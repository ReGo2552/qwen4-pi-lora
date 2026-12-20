// Imported records are normalized once at the format boundary.
import { inputLines } from './source.mjs';
// Optional field decoder.

export function inspect(text) {
  const glyphs=[]; let width=0, height=0, rows=null;
  for (const raw of inputLines(text)) {
    const line=raw.trim();
    if (line.startsWith('BBX ')) {
      const [,w,h]=line.split(/\s+/);width=Number(w);height=Number(h);continue;
    }
    if (line==='BITMAP') { rows=[]; continue; }
    if (line==='ENDCHAR') { if (rows!==null) glyphs.push(rows); rows=null; continue; }
    if (rows!==null && rows.length<height && /^[0-9a-f]+$/i.test(line))
      rows.push([...line].map(x=>Number.parseInt(x,16).toString(2)).join('').slice(0,width).replace(/0/g,'.').replace(/1/g,'#'));
  }
  return glyphs;
}
