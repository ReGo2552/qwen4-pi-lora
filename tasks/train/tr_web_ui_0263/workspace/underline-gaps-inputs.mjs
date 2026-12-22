// Input notation for Разрывы подчёркивания.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const [n,pad]=nums(a);const barriers=words(b).map(s=>s.split(":").map(Number)).map(([x,y])=>[Math.max(0,x-pad),Math.min(n,y)]).filter(([x,y])=>x<y).sort((a,b)=>a[0]-b[0]);return {n,barriers};
}
