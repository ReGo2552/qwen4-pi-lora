// Наследники скобки CSS: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  let d=0,out="";const q=(dep,i)=>m.pairs[Math.min(dep,m.pairs.length-1)][i];for(const k of m.ops){if(k==="open")out+=q(d++,0);if(k==="no-open")d++;if(k==="close"&&d>0)out+=q(--d,1);if(k==="no-close")d=Math.max(0,d-1);if(k==="reset")d=d;}return out||"-";
}
