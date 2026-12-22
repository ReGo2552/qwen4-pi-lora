// Каретка лигатуры: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  return m.positions.map(x=>m.dir==="RTL"?x:x)
   .sort((a,b)=>a-b).map(x=>Math.round(x*m.scale)).join(" ");
}
