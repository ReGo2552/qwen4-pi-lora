// Input notation for Четвертная хрома.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const grid=a.split("/").map(s=>s.split(",").map(Number)),[x,y]=nums(b);return {grid,x:0,y};
}
