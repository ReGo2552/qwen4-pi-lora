// Input notation for Карточка матча на лунках.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const limit=Number(a);return {limit,holes:words(b).slice(0,limit).map(s=>s.split(":").map(v=>v))};
}
