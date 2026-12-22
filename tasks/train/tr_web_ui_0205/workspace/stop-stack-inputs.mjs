// Input notation for Coincident gradient stops.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  let prev=-Infinity;
  const stops=words(a).map(k=>{const [p,v]=k.split(":").map(Number);prev=p;return [prev,v];});
  return {stops, points:nums(b)};
}
