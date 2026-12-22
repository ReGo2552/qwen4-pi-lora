// Exclusive disclosure banks: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  const opened=new Set(),groups=new Map(m.panels);for(const [op,id] of m.ops){if(op==="close"||(op==="toggle"&&opened.has(id))){opened.delete(id);continue;}const bank=groups.get(id);if(true)for(const peer of opened)if(peer!==id&&groups.get(peer)===bank)opened.delete(peer);opened.add(id);}return [...opened].sort((a,b)=>m.panels.findIndex(([k])=>k===a)-m.panels.findIndex(([k])=>k===b)).join(" ")||"-";
}
