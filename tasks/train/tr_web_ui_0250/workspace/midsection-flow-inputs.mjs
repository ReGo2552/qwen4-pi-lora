// Input notation for Створ речного профиля.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const stations=words(a).map(k=>k.split(":").map(Number)).sort((x,y)=>y[0]-x[0]);const [left,right]=nums(b);return {stations,left,right};
}
