// Input notation for Лучи зеркального лабиринта.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const board=a.split("/").map(s=>[...s]);const [r,c,s]=words(b);return {board,r:Number(r),c:Number(c),dir:"UDRL".indexOf(s)};
}
