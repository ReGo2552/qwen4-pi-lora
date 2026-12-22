// Foldable viewport ruler: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  return m.at.map(x=>x<0||x>=m.l+m.g+m.r?"outside":x<m.l?"L"+x:x<m.l+m.g?"hinge":"R"+(x-m.l)).join(" ");
}
