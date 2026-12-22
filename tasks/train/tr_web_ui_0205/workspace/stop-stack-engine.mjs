// Coincident gradient stops: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  return m.points.map(x=>{
    let last;
    for(const [p,v] of m.stops){
      if(p>=x){
        if(!last||last[0]===p)return v;
        return Math.round(last[1]+(v-last[1])*(x-last[0])/(p-last[0]));
      }
      last=[p,v];
    }
    return last[1];
  }).join(" ");
}
