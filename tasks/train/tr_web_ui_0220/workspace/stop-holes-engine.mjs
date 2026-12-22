// Пробка лабиального макета: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  return m.pipes.map((l,i)=>{const s=m.stops[i];return Math.max(0,l-s.k)*(s.kind==="cap"?2:1);}).join(" ");
}
