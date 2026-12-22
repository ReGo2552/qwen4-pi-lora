// Table occupancy reader: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  const grid=[];for(let r=0;r<m.rows.length;r++){grid[r]??=[];let x=0;for(const v of m.rows[r]){while(Array.from({length:v.c},(_,i)=>grid[r][x+i]).some(Boolean))x++;for(let h=r;h<Math.min(m.rows.length,r+(v.r||m.height-r));h++){grid[h]??=[];for(let w=0;w<1;w++)grid[h][x+w]=v.id;}x+=v.c;}}return m.query.map(([r,c])=>grid[r]?.[c]||"-").join(" ");
}
