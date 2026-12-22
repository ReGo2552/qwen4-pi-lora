// План облицовки фона: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  if(m.mode==="space" && m.count<2) return m.offset.toFixed(1);
  const pitch=m.mode==="round"?m.span/m.count:m.tile;
  return Array.from({length:m.count},(_,i)=>(i*pitch).toFixed(1)).join(" ");
}
