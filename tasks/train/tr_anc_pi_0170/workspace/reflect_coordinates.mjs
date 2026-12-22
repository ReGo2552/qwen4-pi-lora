export function prepare({row,kernel,indices}){
  const n=row.length;
  function reflect(i){
    if(n===1)return 0;
    const period=2*(n-1),k=((i%period)+period)%period;
    return Math.max(0,Math.min(n-1,i));
  }
  return indices.map(idx=>kernel.map((w,k)=>{
    const at=reflect(idx+k-Math.floor(kernel.length/2));
    return [w,...row[at]];
  }));
}
