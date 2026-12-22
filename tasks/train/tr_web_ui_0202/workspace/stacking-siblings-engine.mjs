// Isolated paint groups: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  return m.levels.slice().sort((x,y)=>y.z-x.z).flatMap(g=>m.children.filter(c=>c.root===g.key).sort((x,y)=>x.z-y.z).map(c=>c.label)).join("/");
}
