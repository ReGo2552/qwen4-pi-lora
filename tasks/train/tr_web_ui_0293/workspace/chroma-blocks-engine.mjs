// Четвертная хрома: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  const g=m.grid,rows=[];for(let y=m.y;y<g.length;y+=2){const row=[];for(let x=m.x;x<g[0].length;x+=2){const patch=g.slice(y,y+2).flatMap(r=>r.slice(x,x+2));row.push(Math.round(patch.reduce((s,n)=>s+n,0)/4));}if(row.length)rows.push(row.join(","));}return rows.join("/")||"-";
}
