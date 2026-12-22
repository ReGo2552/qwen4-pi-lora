// Input notation for Anacrusis notebook.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const [pickup,span]=nums(a);return {pickup,span, offsets:nums(b).map(n=>Math.max(0,n))};
}
