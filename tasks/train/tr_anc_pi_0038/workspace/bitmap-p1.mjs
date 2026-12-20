// Imported records are normalized once at the format boundary.
import { inputLines } from './source.mjs';

export function inspect(text) {
  const words=inputLines(text).map(line=>line.replace(/^#.*/, '')).join(' ').trim().split(/\s+/);
  const [signature,w,h,...bits]=words;
  if (signature!=='P1' || bits.length!==Number(w)*Number(h)) throw new Error('incomplete raster');
  const rows=[];
  for (let y=0;y<Number(h);y++) {
    rows.push(bits.slice(y*Number(w),(y+1)*Number(w)).map(v=>v==='1'?'#':'.').join(''));
  }
  return rows;
}
