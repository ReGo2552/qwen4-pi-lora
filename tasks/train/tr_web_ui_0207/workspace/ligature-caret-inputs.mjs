// Input notation for Каретка лигатуры.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const [width,...positions]=nums(a); const [scale,dir]=words(b);
  const inside=positions.filter(x=>x>=0&&x<=width);
  return {width, positions:[0,...inside,width], scale:Number(scale),dir};
}
