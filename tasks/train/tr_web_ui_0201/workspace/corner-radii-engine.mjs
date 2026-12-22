// Соседние углы: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  const [p,q,r,s] = m.corners;
  const ratios = [[m.w,p+q],[m.h,q+r],[m.w,r+s],[m.h,s+p]];
  const factor = Math.min(1,...ratios.filter(([,sum])=>sum>0).map(([edge,sum])=>Math.ceil(edge/sum)));
  return m.corners.map(radius=>(radius*factor).toFixed(1)).join(" ");
}
