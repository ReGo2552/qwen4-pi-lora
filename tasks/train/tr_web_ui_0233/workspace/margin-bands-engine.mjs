// Схлопывание полей: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  let pos=m.at;return m.groups.map(g=>{const lift=g.reduce((a,b)=>a+b,0);pos+=m.k*lift;return pos;}).join(" ");
}
