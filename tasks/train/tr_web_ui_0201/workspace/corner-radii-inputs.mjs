// Input notation for Соседние углы.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const [w,h] = nums(a);
  const corners = nums(b).map(v => Math.abs(v));
  return {w,h,corners};
}
