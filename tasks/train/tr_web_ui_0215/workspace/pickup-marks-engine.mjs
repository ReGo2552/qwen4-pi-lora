// Anacrusis notebook: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  return m.offsets.map(n=>{if(n<0)return "-";if(n<m.pickup)return "0:"+(n+1);const t=n-m.pickup;return 1+Math.round(t/m.span)+":"+(t%m.span+1);}).join(" ");
}
