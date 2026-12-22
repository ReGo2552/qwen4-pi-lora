// Input notation for Ряд с пропуском.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const [raw,side]=words(b);return {strip:[...a.trim()],n:Number(raw)+1,side};
}
