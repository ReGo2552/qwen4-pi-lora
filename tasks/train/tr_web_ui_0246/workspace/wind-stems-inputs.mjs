// Input notation for Оперение погодной стрелки.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const symbols=words(b);return {symbols,values:words(a).map(s=>{const n=Number(s);return Number.isFinite(n)&&n>=0?5*Math.floor(n/5):null;})};
}
