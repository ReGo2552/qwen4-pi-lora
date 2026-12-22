// Input notation for Полоса авторазмещения Grid.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const [cols,mode]=words(b);return {cols:+cols,dense:mode==="dense",widths:nums(a).map(x=>Math.min(+cols,Math.max(2,x)))};
}
