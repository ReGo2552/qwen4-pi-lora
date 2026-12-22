// Tabular decimal guide: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  return m.items.map(k=>"_".repeat(Math.abs(m.goal-k.at))+k.text).join("/");
}
