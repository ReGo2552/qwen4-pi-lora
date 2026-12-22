// Протокол гребного слалома: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  const penalty=new Map();for(const [g,mk] of m.notes){const n=mk==="M"?50:2;penalty.set(g,n);}const p=[...penalty.values()].reduce((s,x)=>s+x,0);return p+":"+(m.time+p).toFixed(2);
}
