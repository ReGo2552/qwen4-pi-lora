// Input notation for Isometric tile coordinates.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const [ox,oy,w,h]=nums(a);return {w,h,pts:words(b).map(s=>s.split(",").map(Number)).map(([x,y])=>[x-ox,y])};
}
