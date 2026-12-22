// Isometric tile coordinates: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  return m.pts.map(([x,y])=>{const u=x/m.w+y/m.h,v=y/m.h-x/m.w;return Math.trunc(u)+","+Math.trunc(v);}).join(" ");
}
