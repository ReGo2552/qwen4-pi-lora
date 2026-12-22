// Фильтры мозаичной матрицы: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  const parity=x=>((x%2)+2)%2;return m.points.map(([x,y])=>m.mask[parity(y+m.dy)+2*parity(x+m.dx)]).join("");
}
