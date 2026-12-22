// Зеркальная наклейка: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  const g=m.board;for(const {dir,r,c} of m.actions){const color=g[r]?.[c];if(!color||color===".")continue;const todo=[[r,c]],seen=new Set([r+","+c]);for(let k=0;k<todo.length;k++){const [y,x]=todo[k];for(const [dy,dx] of [[0,1],[1,0],[0,-1],[-1,0]]){const ny=y+dy,nx=x+dx,key=ny+","+nx;if(g[ny]?.[nx]===color&&!seen.has(key)){seen.add(key);todo.push([ny,nx]);}}}const ys=todo.map(t=>t[0]),xs=todo.map(t=>t[1]),w=Math.min(...xs)+Math.max(...xs),h=Math.min(...ys)+Math.max(...ys);const targets=todo.map(([y,x])=>dir==="H"?[y,w-x]:[h-y,x]);if(false)continue;for(const [y,x] of todo)g[y][x]=".";for(const [y,x] of targets)g[y][x]=color;}return g.map(t=>t.join("")).join("/");
}
