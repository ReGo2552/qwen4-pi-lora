export function calculate({board,actor,last}) {
  const low=actor===0?6:0;
  const high=low+6;
  const side=board.slice(low,high).reduce((a,b)=>a+b,0);
  const picked=[];
  for(let cursor=last;cursor>=low && cursor<high;cursor-=1){
    const count=board[cursor];
    if(count!==2 && count!==3) break;
    picked.push(cursor);
  }
  const harvest=picked.reduce((sum,cursor)=>sum+board[cursor],0);
  const taken=harvest;
  if(taken>0)for(const cursor of picked)board[cursor]=0;
  return {pits:board,taken,last};
}
