// Лимит красочного слоя: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  return m.patches.map(p=>{const sum=p.inks.reduce((s,x)=>s+x,0),budget=Math.max(0,m.limit-p.black);const scale=sum>budget?m.limit/sum:1;return [...p.inks.map(x=>x*scale),p.black].map(x=>x.toFixed(1)).join(",");}).join("/");
}
