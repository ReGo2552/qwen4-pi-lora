// Input notation for Линии магического квадрата.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const rows=a.split("/").map(s=>s.split(",").map(v=>Math.abs(Number(v))));return {rows,goal:Number(b)};
}
