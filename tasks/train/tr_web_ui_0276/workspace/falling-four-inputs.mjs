// Input notation for Четвёрка на полосе.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const [w,h]=nums(a);return {w,h,moves:nums(b).filter(x=>x>0&&x<w)};
}
