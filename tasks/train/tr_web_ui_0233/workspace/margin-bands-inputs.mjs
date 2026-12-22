// Input notation for Схлопывание полей.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const [at,k]=nums(b);const groups=a.split("|").map(s=>nums(s)).filter(g=>g.length).map(g=>g.map(v=>Math.max(0,v)));return {groups,at,k};
}
