// Input notation for Knight tour card.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const [h,w]=nums(a);return {w,h,cells:words(b).map(s=>s.split(",").map(v=>Math.abs(Number(v))))};
}
