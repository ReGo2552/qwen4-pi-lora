export function prepare({points,axes,fraction}) {
  const ends=[0];
  for(let i=1;i<points.length;i++){
    const dx=(points[i][0]-points[i-1][0])*axes[0];
    const dy=(points[i][1]-points[i-1][1])*axes[1];
    ends.push(ends.at(-1)+Math.abs(dx)+Math.abs(dy));
  }
  return {points,ends,fraction};
}
