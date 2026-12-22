// Input notation for Станционный барометр.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  return {ref:Number(b),samples:words(a).map(s=>s==="/"?null:Number(s))};
}
