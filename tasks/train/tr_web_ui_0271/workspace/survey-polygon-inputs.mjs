// Input notation for Рамка геоборда.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const rings=a.split("/").map(s=>words(s).map(v=>v.split(",").map(Number)));const scale=Number(b);return {rings,unit:scale};
}
