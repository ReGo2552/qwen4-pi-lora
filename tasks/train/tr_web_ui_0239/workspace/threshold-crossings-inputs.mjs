// Input notation for Пересечения Observer.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const thresholds=nums(a).sort((a,b)=>a-b);return {thresholds,ratios:nums(b)};
}
