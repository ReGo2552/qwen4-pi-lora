// Input notation for Фильтры мозаичной матрицы.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const [cx,cy,...points]=words(b);return {mask:[...a.trim()],dx:Number(cx),dy:0,points:points.map(p=>p.split(",").map(Number))};
}
