// Оперение погодной стрелки: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  const [flag,long,short,calm]=m.symbols;return m.values.map(n=>{if(n===null)return "?";if(n===0)return calm;const f=Math.floor(n/50);const left=n;const tail=Math.floor(left/10);return flag.repeat(f)+long.repeat(tail)+(left%10?short:"");}).join("/");
}
