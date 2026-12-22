// Input notation for Длина переносимой серии.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const [free,empty]=nums(a);const [target,...req]=words(b);return {free,empty,target,req:req.map(n=>Math.abs(Number(n)))};
}
