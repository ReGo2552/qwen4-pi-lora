// Input notation for Проба пунктира.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  let pattern=nums(a);
  if(pattern.length%2) pattern=pattern.concat(pattern.slice(0,-1));
  return {pattern, at:nums(b)};
}
