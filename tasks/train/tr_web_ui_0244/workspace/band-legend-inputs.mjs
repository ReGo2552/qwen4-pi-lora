// Input notation for Разрывы легенды высот.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const bands=words(a).map(s=>{const [l,h,k]=s.split(":");return {lo:+l,hi:+h,k};});const top=bands.at(-1).hi;return {bands,top,at:nums(b)};
}
