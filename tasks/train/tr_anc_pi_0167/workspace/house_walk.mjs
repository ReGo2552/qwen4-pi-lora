export function prepare({pits,actor,pit}) {
  const board=pits.slice();
  let seeds=board[pit];
  board[pit]=0;
  let last=pit;
  while(seeds>0){
    last=(last+1)%12;
    if(last===0) continue;
    board[last]+=1;
    seeds-=1;
  }
  return {board,actor,last};
}
