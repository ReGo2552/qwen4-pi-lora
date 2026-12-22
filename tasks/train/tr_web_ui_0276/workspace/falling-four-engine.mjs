// Четвёрка на полосе: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  const g=Array.from({length:m.h},()=>Array(m.w).fill("."));let n=0;for(const c of m.moves){const r=g.findIndex(row=>row[c]===".");if(r<0)continue;const color=(n++%2)?"O":"X";g[r][c]=color;for(const [dr,dc] of [[1,0],[0,1],[1,1],[1,-1]]){let count=1;for(const sign of [-1,1]){let y=r+dr*sign,x=c+dc*sign;while(g[y]?.[x]===color){count++;y+=dr*sign;x+=dc*sign;}}if(count>4)return color+":"+n;}}return "-:"+n;
}
