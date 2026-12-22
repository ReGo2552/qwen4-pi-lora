// Режим заливки: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  return m.points.map(p=>{
   const n=m.events.reduce((s,[x,d])=>s+(x<p?d:0),0);
   return Number(m.mode==="nonzero"?n!==0:Math.abs(n)%2===1);
  }).join("");
}
