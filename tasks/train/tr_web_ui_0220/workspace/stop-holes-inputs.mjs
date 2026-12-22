// Input notation for Пробка лабиального макета.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const pipes=nums(a);const stops=words(b).map(v=>{const [kind,k]=v.split(":");return {kind,k:Math.abs(Number(k))};});return {pipes,stops};
}
