// Секундомер эстафеты: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  return m.keys.map(i=>{if(i<0||i>=m.taps.length)return "_";return ((m.taps[i]-(0))/100).toFixed(2);}).join(" ");
}
