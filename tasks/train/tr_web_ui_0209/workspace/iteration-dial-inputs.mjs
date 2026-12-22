// Input notation for Предпросмотр CSS-анимации.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const [length,iterations]=nums(a);const [dir,...times]=words(b);
  return {dir,iterations, tick:times.map(t=>Math.max(0,Number(t)/length))};
}
