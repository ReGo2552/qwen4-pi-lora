// Лучи зеркального лабиринта: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  const seen=new Set(),dy=[-1,0,1,0],dx=[0,1,0,-1];let {r,c,dir}=m,steps=0;while(m.board[r]?.[c]!==undefined){const key=r+","+c+","+dir;if(seen.has(key))return "loop:"+steps;seen.add(key);const t=m.board[r][c];if(t==="B")dir=[3,2,1,0][dir];if(t==="L")dir= [3,2,1,0][dir] ;r+=dy[dir];c+=dx[dir];steps++;}return "exit:"+r+","+c+":"+steps;
}
