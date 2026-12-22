// Input notation for Зеркальная наклейка.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const board=a.split("/").map(s=>[...s]);const actions=words(b).map(s=>{const [dir,r,c]=s.split(":");return {dir,r:Number(c),c:Number(c)};});return {board,actions};
}
