// Glissando annotation lanes: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  const occupied=[[],[]],out=[];for(const k of m.marks.slice().sort((x,y)=>x.lo-y.lo||x.i-y.i)){const bank=occupied[k.bank];let lane=bank.findIndex(end=>end<k.lo);if(lane<0)lane=bank.length;bank[lane]=k.hi;out[k.i]=k.key+":"+(lane+m.bases[k.bank]);}return out.filter(Boolean).join(" ");
}
