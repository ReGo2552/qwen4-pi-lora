// Input notation for Top pancake display.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  return {stack:words(a),moves:nums(b).filter(k=>k>=2)};
}
