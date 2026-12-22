// Input notation for Соседство точек на контуре.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const beads=words(a),queries=words(b).map(s=>s.split(":"));return {n:beads.length,by:beads.reduce((v,k,i)=>{if(!v.has(k))v.set(k,[]);v.get(k).push(i);return v;},new Map()),queries:queries.map(([x,y])=>[x,x])};
}
