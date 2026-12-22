// Input notation for Квадрантные азимуты.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const [north,east]=nums(a);const az=Math.atan2(north,east)*180/Math.PI;return {az,zero:!north&&!east,rot:nums(b)};
}
