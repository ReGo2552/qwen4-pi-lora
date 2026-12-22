// Регистр фальштона: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  return m.masks.map(mask=>{const amount=m.reeds.reduce((sum,p,i)=>sum+p[0],0);return m.pitches.map(k=>k+amount).join(",");}).join(";");
}
