// Input notation for Квадратный пиксель.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const [w,h]=nums(a),[pair,th]=words(b),[num,den]=pair.split(":").map(Number);return {ratio:w/h,height:+th};
}
