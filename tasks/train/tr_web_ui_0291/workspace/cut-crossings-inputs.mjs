// Input notation for Нулевая точка монтажа.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const [at,dir]=words(b);return {samples:nums(a),at:Number(at),dir:"rising"};
}
