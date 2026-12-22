// Область света Akari: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  const lit=new Set(),bulbs=new Set(m.lamps.map(x=>x.join(",")));let hits=0;for(const [r,c] of m.lamps){lit.add(r+","+c);for(const [dr,dc] of [[1,0],[-1,0],[0,1],[0,-1]]){let y=r+dr,x=c+dc;while(m.g[y]?.[x]==="."){const key=y+","+x;lit.add(key);if(bulbs.has(key))hits++;y+=dr;x+=dc;}}}return lit.size+":"+(hits);
}
