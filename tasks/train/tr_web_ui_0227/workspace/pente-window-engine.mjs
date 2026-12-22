// Ряд с пропуском: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  const hints=new Set();for(let start=0;start+m.n<=m.strip.length;start++){const span=m.strip.slice(start,start+m.n),k=span.indexOf(".");if(k>=0&&span.includes(m.side))hints.add(start+k);}return [...hints].sort((a,b)=>a-b).join(",")||"-";
}
