// Две ветви расходной кривой: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  let up=true;return m.levels.map((n,i)=>{if(i&&n>m.levels[i-1])up=true;else if(i&&n<=m.levels[i-1])up=false;return (up?"R":"F")+":"+Math.max(0,n)*(up?m.rise:m.fall);}).join(" ");
}
