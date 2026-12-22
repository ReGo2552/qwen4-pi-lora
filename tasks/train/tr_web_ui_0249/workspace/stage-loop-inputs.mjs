// Input notation for Две ветви расходной кривой.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const [rise,fall]=nums(b);return {levels:nums(a).map(n=>Math.max(0,n)),rise,fall};
}
