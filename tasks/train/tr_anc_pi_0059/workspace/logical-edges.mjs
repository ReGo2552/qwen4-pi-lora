// Imported records are normalized once at the format boundary.
import { inputLines } from './source.mjs';

export function inspect(text) {
  return inputLines(text).filter(s=>s.trim()).map(line=>{
    const [mode,dir,...raw]=line.trim().split(/\s+/);
    const [bs,be,is,ie]=raw.map(Number);
    const normal=dir==='ltr';
    if (mode==='horizontal-tb') return [bs,normal?ie:is,be,normal?is:ie];
    const top=is, bottom=ie;
    return mode==='vertical-rl' ? [top,bs,bottom,be] : [top,be,bottom,bs];
  });
}
