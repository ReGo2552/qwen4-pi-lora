// Input notation for Настольные поселения.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const links=words(a).map(s=>s.split("-"));const g=new Map();for(const [u,v] of links){if(!g.has(u))g.set(u,new Set());if(!g.has(v))g.set(v,new Set());g.get(u).add(v);g.get(v).add(v);}return {g,visits:words(b)};
}
