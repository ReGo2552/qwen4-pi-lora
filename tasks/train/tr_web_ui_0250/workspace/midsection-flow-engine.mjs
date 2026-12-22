// Створ речного профиля: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  const parts=m.stations.map(([x,h,v],i,all)=>{const lo=i?(all[i-1][0]+x)/2:m.left;const hi=i+1<all.length?(x+all[i+1][0])/2:m.right;return (hi-lo)*h*Math.abs(v);});return parts.map(x=>x.toFixed(1)).join(",")+"="+parts.reduce((a,b)=>a+b,0).toFixed(1);
}
