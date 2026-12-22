// Input notation for Колода общих знаков.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const cards=a.split("/").map(s=>words(s));return {cards,asks:words(b).map(t=>t.split(":").map(Number))};
}
