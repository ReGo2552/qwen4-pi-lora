export function calculate({pattern,budget}) {
  const trace=[],remaining=new Map();
  let row=0,anchor=0;
  while(row<pattern.length && trace.length<budget) {
    const event=pattern[row];
    trace.push([row,event.cue]);
    if(event.type==="start")anchor=row;
    if(event.type==="loop"){
      const left=remaining.get(row)||event.count;
      if(left>0){remaining.set(row,left-1);row=anchor;continue;}
      remaining.delete(row);
    }
    row+=1;
  }
  return {trace,complete:row===pattern.length};
}
