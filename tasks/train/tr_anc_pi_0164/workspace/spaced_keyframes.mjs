export function prepare({frames,at}) {
  const offsets=frames.map(([x])=>x),values=frames.map(([,v])=>v);
  if(offsets[0]===null)offsets[0]=0;
  if(offsets.at(-1)===null)offsets[offsets.length-1]=1;
  for(let i=0;i<offsets.length-1;) {
    let j=i+1;
    while(offsets[j]===null)j++;
    for(let k=i+1;k<j;k++)
      offsets[k]=offsets[i]+(offsets[j]-offsets[i])*(k-i)/(j-i+1);
    i=j;
  }
  return {offsets,values,at};
}
