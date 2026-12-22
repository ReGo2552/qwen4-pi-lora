// Маршрут букв: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  const g=m.board;function visit(r,c,k,w,used){if(g[r]?.[c]!==w[k]||used.has(r+","+c))return false;if(k+1===w.length)return true;const next=new Set(used);next.add(r+","+c);for(let y=-1;y<2;y++)for(let x=-1;x<2;x++)if((x||y)&&visit(r+y,c+x,k+1,w,used))return true;return false;}return m.queries.map(w=>g.some((row,r)=>row.some((v,c)=>visit(r,c,0,w,new Set())))?"Y":"N").join(" ");
}
