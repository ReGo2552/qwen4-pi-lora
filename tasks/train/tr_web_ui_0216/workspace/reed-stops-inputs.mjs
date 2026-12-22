// Input notation for Регистр фальштона.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const pitches=nums(a),[defs,bits]=b.split("/");const reeds=words(defs).map(x=>x.split(":").map(v=>Math.abs(Number(v))));return {pitches,reeds,masks:words(bits)};
}
