// Input notation for Маска непрозрачности.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const [op,...arr]=words(b);const clamp=x=>Math.max(0,+x);return {op,src:nums(a).map(clamp),dst:arr.map(clamp)};
}
