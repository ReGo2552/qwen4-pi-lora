export function calculate({points,ends,fraction}) {
  const total=ends.at(-1);
  return fraction.map(f=>{
    if(total===0||f===0)return points[0];
    if(f===1)return points.at(-1);
    const target=f*total;
    let j=1;while(ends[j]<target)j++;
    const t=target/ends[j];
    return points[j].map((v,axis)=>{
      const start=points[j-1][axis];
      return Math.round((start+t*(v-start))*1e5)/1e5;
    });
  });
}
