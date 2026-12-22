// Input notation for Isolated paint groups.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const levels=words(a).map(s=>{const [key,z]=s.split(":");return {key,z:Number(z)};});
  const children=words(b).map(s=>{const [root,rest]=s.split("/");const [label,z]=rest.split(":");return {root,label,z:Math.abs(Number(z))};});
  return {levels,children};
}
