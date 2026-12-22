export function calculate({tokens,centers,legal}) {
  if(!centers.length)return [];
  const cuts=[0];
  for(let i=1;i<centers.length;i++) {
    const next=centers[i];
    let begin=next;
    for(let k=centers[i-1]+1;k<next;k++) {
      if(legal.has(JSON.stringify(tokens.slice(k,next)))) {begin=k;}
    }
    cuts.push(begin);
  }
  cuts.push(tokens.length);
  return cuts.slice(0,-1).map((lo,i)=>tokens.slice(lo,cuts[i+1]));
}
