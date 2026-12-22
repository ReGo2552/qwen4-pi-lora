// Input notation for Лимит красочного слоя.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const limit=Number(b);return {limit,patches:words(a).map(s=>s.split(",").map(Number)).map(([c,m,y,k])=>({inks:[c,m,y],black:k}))};
}
