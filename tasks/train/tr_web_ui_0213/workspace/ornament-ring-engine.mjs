// Школа форшлага: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  const result=[];for(const [i,t] of m.tones.entries()){const sets=m.groups.filter(g=>g[0]===i);for(const [,offsets] of sets.slice(0,1))for(const d of offsets)result.push(t+d);result.push(t);}return result.join(" ");
}
