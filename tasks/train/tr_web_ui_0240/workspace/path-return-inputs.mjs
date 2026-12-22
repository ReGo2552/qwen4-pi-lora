// Input notation for Текущая точка контура.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const start=nums(a);const commands=words(b).map(k=>{const [op,arg]=k.split(":");const coords=(arg||"0").split(",").map(n=>Math.abs(Number(n)));return [op,...coords];});return {start,commands};
}
