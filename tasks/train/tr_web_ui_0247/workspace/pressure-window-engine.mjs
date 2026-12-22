// Станционный барометр: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  return m.samples.map(x=>{if(x===null)return "?";const lo=x+900,hi=x+1000;return (Math.abs(lo-m.ref)<Math.abs(hi-m.ref)?lo:hi).toFixed(1);}).join(" ");
}
