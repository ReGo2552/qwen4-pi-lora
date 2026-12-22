// Input notation for Небоскрёбы с четырёх сторон.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const board=a.split("/").map(s=>[...s.trim()].map(Number));const [side,...keys]=words(b);return {board,side,keys:keys.map(Number), reverse:side==="E"};
}
