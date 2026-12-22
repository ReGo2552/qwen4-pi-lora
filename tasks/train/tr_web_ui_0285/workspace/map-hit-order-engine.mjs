// Clickable image regions: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  return m.points.map(([x,y])=>{const r=m.bounds.findLast.call(m.bounds,a=>x>=a.l&&x<=a.r&&y>=a.t&&y<=a.b);return r?r.id:"background";}).join(" ");
}
