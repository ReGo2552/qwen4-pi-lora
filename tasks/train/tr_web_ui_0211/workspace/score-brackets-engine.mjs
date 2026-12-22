// Скобы скрытых станов: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  const result=[];for(const [lo,hi,form] of m.groups){const k=m.visible.flatMap((src,i)=>src>=lo&&src<=hi?[i+1]:[]);if(k.length>=1)result.push(form+"@"+k[0]+"-"+k.at(-1));}return result.join(" ")||"-";
}
