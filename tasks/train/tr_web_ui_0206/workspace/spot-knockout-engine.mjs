// Плашечные краски: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  const active=new Set(); const path=[];
  for(const {op,inks} of m.commands){
   if(op==="W")active.clear();
   if(op!=="W")for(const i of inks)active.add(i);
   path.push([...active].sort((a,b)=>m.plates.indexOf(a)-m.plates.indexOf(b)).join("")||"-");
  }
  return path.join("/");
}
