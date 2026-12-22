// Карта подач тай-брейка: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  return m.nums.map(n=>{if(n<1)return "-";const other=m.opener==="A"?"B":"A";const s=Math.floor((n-1)/2)%2?other:m.opener;return s+(n%2?"R":"L");}).join(" ");
}
