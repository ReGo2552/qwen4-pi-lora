// Input notation for Native meter colour zones.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const [min,low,high,max,optimum]=nums(a);const clamp=x=>Math.min(max,Math.max(min,x));return {low,high,opt:clamp(optimum),values:nums(b).map(x=>x)};
}
