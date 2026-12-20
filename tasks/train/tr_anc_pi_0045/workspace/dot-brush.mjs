// Imported records are normalized once at the format boundary.
import { inputLines } from './source.mjs';

export function inspect(text) {
  const [first,...commands]=inputLines(text);
  const [,w,h]=first.trim().split(/\s+/);
  let live=new Set();
  const valid=(x,y)=>x>=0 && y>=0 && x<Number(w) && y<Number(h);
  for (const cmd of commands) {
    const [op,v,u]=cmd.trim().split(/\s+/), a=Number(v), b=Number(u);
    if (op==='SHIFT') {
      const shifted=new Set();
      for (const k of live) {
        const [x,y]=k.split(',').map(Number);
        shifted.add([x+a,y+b].join(',')); // keep outside crop
      }
      live=shifted;
    } else if (valid(a,b)) {
      if (op==='MARK') live.add([a,b].join(','));
      if (op==='WIPE') live.delete([a,b].join(','));
    }
  }
  return Array.from({length:Number(h)},(_,y)=>Array.from({length:Number(w)},(_,x)=>live.has([x,y].join(','))?'#':'.').join(''));
}
