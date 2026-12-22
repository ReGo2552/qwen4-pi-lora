// Input notation for План облицовки фона.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const [span,tile]=nums(a); const [mode,offset]=words(b);
  const count=mode==="round"?Math.max(1,Math.floor(span/tile)):Math.floor(span/tile);
  return {span,tile,mode,offset:Number(offset),count};
}
