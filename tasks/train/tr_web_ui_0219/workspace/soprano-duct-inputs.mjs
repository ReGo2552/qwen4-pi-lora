// Input notation for Каденции фраз.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const pitches=nums(a);return {pitches,breaks:new Set(nums(b).map(n=>n))};
}
