// Input notation for Flex shrink freeze desk.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const cells=words(a).map(s=>s.split(":").map(Number)).map(([size,min,shrink])=>({size,min,weight:shrink}));return {cells,limit:Number(b)};
}
