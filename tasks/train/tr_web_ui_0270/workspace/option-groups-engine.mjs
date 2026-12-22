// Отчёт формы выбора: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  return m.entries.filter(e=>m.selected.has(e.value)&&true).map(e=>e.value).join(",")||"-";
}
