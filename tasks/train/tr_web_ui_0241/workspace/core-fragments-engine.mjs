// Линейка керна: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  return m.marks.map(x=>{const s=m.spans.find(v=>x>=v.from&&x<=v.until);return s?String(s.depth+x-s.from):"-";}).join(" ");
}
