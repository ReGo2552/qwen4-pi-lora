// Соседство точек на контуре: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  return m.queries.map(([x,y])=>{let best=Infinity;for(const i of m.by.get(x)||[])for(const j of m.by.get(y)||[])if(i!==j){const gap=Math.abs(i-j);best=Math.min(best,gap-1);}return Number.isFinite(best)?String(best):"-";}).join(" ");
}
