// Range step picker: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  return m.values.map(x=>m.lo+m.step*Math.min(m.last,Math.max(0,Math.floor((x-m.lo)/m.step)))).join(" ");
}
