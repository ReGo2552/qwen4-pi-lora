// Input notation for Foldable viewport ruler.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const [l,g,r]=nums(a);return {l,g,r,at:nums(b).map(x=>Math.abs(x))};
}
