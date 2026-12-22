// Небоскрёбы с четырёх сторон: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  return m.keys.map(k=>{const ray=(m.side==="W"||m.side==="E")?m.board[k].slice():m.board.map(row=>row[k]);if(m.reverse)ray.reverse();let top=-1,count=0;for(const h of ray)if(h>=top){top=h;count++;}return count;}).join(" ");
}
