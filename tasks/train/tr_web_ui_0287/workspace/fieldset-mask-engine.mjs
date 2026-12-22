// Пропуск заблокированных полей: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  return m.items.filter(([,g,part])=>!m.groups.has(g)||part==="later").map(x=>x[0]).join(" ")||"-";
}
