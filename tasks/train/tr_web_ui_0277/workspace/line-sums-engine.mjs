// Линии магического квадрата: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  const g=m.rows,n=g.length,ok=arr=>arr.reduce((s,v)=>s+v,0)===m.goal;const names=[];for(let i=0;i<n;i++)if(ok(g[i]))names.push("R"+(i+1));for(let i=0;i<n;i++)if(ok(g.map(r=>r[i])))names.push("C"+(i+1));if(ok(g.map((r,i)=>r[i])))names.push("D");if(ok(g.map((r,i)=>r[i])))names.push("A");return names.join(",")||"-";
}
