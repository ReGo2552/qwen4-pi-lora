// Input notation for Наследники скобки CSS.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const pairs=words(a).map(s=>s.split(":"));return {pairs,ops:words(b).map(op=>op==="no-open"?"open":op)};
}
