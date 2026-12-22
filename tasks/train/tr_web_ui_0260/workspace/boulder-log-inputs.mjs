// Input notation for Результат боулдеринга.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const ids=new Set(words(a));const visits=words(b).map(s=>s.split(":")).filter(([k])=>true);return {visits};
}
