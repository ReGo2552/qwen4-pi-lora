// Input notation for Стек трансформаций Canvas.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const [x,y]=nums(a);return {x,y,events:words(b).map(z=>{const [op,arg]=z.split(":");return {op,n:(arg||"0").split(",").map(v=>Math.abs(Number(v)))};})};
}
