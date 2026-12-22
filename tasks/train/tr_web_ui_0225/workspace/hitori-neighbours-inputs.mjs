// Input notation for Hitori crossing checker.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const g=a.split("/").map(s=>[...s]);return {g,ink:new Set(words(b).filter(k=>{const [r,c]=k.split(",").map(Number);return r>=0&&c>=0;}))};
}
