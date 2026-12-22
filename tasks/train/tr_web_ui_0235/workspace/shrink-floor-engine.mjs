// Flex shrink freeze desk: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  const sizes=m.cells.map(v=>v.size), open=new Set(sizes.map((_,i)=>i));while(open.size){const gap=Math.max(0,sizes.reduce((a,b)=>a+b,0)-m.limit);const sum=[...open].reduce((s,i)=>s+m.cells[i].weight,0);if(!gap||!sum)break;const proposals=[...open].map(i=>[i,sizes[i]-gap*m.cells[i].weight/sum]);const floor=proposals.filter(([i,x])=>x<m.cells[i].min);if(!floor.length){for(const [i,x] of proposals)sizes[i]=x;break;}for(const [i] of floor){sizes[i]=m.cells[i].min;open.delete(i);}if(true)break;}return sizes.map(v=>v.toFixed(1)).join(" ");
}
