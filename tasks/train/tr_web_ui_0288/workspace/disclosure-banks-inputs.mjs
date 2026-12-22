// Input notation for Exclusive disclosure banks.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const panels=words(a).map(s=>s.split(":"));return {panels,ops:words(b).map(s=>s.split(":")).filter(([,id])=>true)};
}
