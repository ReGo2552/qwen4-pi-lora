// Порядок подсветок: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  return m.active.map(k=>m.regs.get(k)).filter(Boolean).sort((a,b)=>a.n-b.n).map(x=>x.k).join(" ")||"-";
}
