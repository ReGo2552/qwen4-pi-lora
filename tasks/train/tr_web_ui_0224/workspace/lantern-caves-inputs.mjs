// Input notation for Область света Akari.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const g=a.split("/").map(s=>[...s]);const lamps=Array.from(new Set(words(b))).map(s=>s.split(",").map(Number)).filter(([r,c])=>Boolean(g[r]?.[c]));return {g,lamps};
}
