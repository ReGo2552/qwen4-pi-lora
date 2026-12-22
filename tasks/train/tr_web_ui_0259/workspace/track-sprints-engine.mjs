// Очки велотрека: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  const totals=new Map(m.roster.map(k=>[k,0])),place=new Map();for(const {op,order} of m.events){if(op==="s"||op==="f"){order.forEach((k,i)=>{if(op==="f")place.set(k,i);if(i<4)totals.set(k,totals.get(k)+[5,3,2,1][i]*(op==="f"?1:1));});}else if(order.length){const k=order[0];totals.set(k,totals.get(k)+(op==="plus"?20:-20));}}return m.roster.slice().sort((x,y)=>totals.get(y)-totals.get(x)||(place.get(x)??999)-(place.get(y)??999)).map(k=>k+"="+totals.get(k)).join("/");
}
