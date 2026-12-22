// Input notation for Range step picker.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const [lo,hi,step]=nums(a);return {lo,step,last:Math.ceil((hi-lo)/step),values:nums(b)};
}
