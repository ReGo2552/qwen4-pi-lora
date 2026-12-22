// Input notation for Пропуск заблокированных полей.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const groups=new Set(words(a).filter(k=>k.endsWith(":off")).map(k=>k.split(":")[0]));return {groups,items:words(b).map(z=>z.split(":")).filter(x=>true)};
}
