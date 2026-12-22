// Native meter colour zones: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  const zone=n=>n<m.low?-1:n>m.high?1:0;const pref=zone(m.opt);return m.values.map(n=>{const gap=Math.abs(zone(n)-pref);return n+":"+(gap===0?"good":"warn");}).join(" ");
}
