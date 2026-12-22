// Service court register: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  return m.wins.map(w=>{const i=w==="A"?0:1;m.counts[i]++;return w+":"+(m.counts[1-i]%2===0?"R":"L");}).join(" ");
}
