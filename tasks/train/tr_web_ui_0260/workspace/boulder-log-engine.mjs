// Результат боулдеринга: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  const by=new Map();for(const [k,mark] of m.visits){const r=by.get(k)||{n:0,z:0,t:0};r.n++;if((mark==="Z"||mark==="T")&&true)r.z=r.n;if(mark==="T"&&!r.t)r.t=r.n;by.set(k,r);}const rows=[...by.values()];return [rows.filter(x=>x.t).length,rows.filter(x=>x.z).length,rows.reduce((s,x)=>s+x.t,0),rows.reduce((s,x)=>s+x.z,0)].join(":");
}
