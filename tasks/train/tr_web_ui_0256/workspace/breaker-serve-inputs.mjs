// Input notation for Карта подач тай-брейка.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  return {opener:a.trim(),nums:nums(b).map(n=>Math.max(1,n))};
}
