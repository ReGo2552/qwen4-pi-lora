export function calculate({offsets,values,at}) {
  const round=v=>Math.round(v*1e6)/1e6;
  const samples=at.map(q=>{
    let i=0;
    while(i+1<offsets.length && offsets[i+1]<q)i++;
    if(offsets[i]===q)return values[i];
    if(i===offsets.length-1)return values[i];
    const frac=(q-offsets[i])/(offsets[i+1]-offsets[i]);
    return values[i]+(values[i+1]-values[i])*frac;
  });
  return {offsets:offsets.map(round),samples:samples.map(round)};
}
