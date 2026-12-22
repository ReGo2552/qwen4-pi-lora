// Адаптивные карточки иллюстраций: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  return m.keys.filter(t=>m.w*t.l[1]>=m.h*t.l[0]&&m.w*t.u[1]<=m.h*t.u[0]).map(t=>t.k).join(",")||"-";
}
