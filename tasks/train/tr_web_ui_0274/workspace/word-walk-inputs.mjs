// Input notation for Маршрут букв.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const board=a.split("/").map(row=>[...row.toUpperCase()]);return {board,queries:words(b).map(w=>w)};
}
