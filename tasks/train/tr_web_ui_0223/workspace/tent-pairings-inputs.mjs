// Input notation for Поле «Палатки и деревья».
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const g=a.split("/");const tents=words(b).map(s=>s.split(",").map(Number)).filter(([r,c])=>g[r]?.[c]===".");return {g,tents};
}
