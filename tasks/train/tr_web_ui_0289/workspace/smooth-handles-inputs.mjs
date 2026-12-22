// Input notation for Отражённая ручка SVG.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const initial=a.split(",").map(Number);return {initial,cmd:words(b).map(t=>{const [op,cs]=t.split(":");return {op,xy:cs.split(",").map(v=>Math.abs(Number(v)))};})};
}
