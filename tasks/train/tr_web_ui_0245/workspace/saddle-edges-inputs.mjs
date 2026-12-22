// Input notation for Contour-cell connector.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const v=nums(a),h=Number(b);return {flags:v.map(x=>x>h),mean:v.reduce((s,n)=>s+n,0)/4,level:h};
}
