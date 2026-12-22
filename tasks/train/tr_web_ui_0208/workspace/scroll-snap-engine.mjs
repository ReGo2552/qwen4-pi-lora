// Snapport alignment: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  return m.cards.map(([at,n,side])=>{
   const fraction=side==="end"?1:side==="center"?0.5:0;
   const raw=Number(at)-m.start+fraction*(Number(n)-m.window);
   return Math.max(0,raw).toFixed(1);
  }).join(" ");
}
