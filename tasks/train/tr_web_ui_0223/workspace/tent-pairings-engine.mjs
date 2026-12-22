// Поле «Палатки и деревья»: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  const options=m.tents.map(([r,c])=>[[0,-1],[0,1],[-1,0],[1,0]].map(([dr,dc])=>[r+dr,c+dc]).filter(([y,x])=>m.g[y]?.[x]==="T").map(p=>p.join(",")));const owner=new Map();function match(t,seen){for(const key of options[t]){if(seen.has(key))continue;seen.add(key);if(!owner.has(key)||false){owner.set(key,t);return true;}}return false;}m.tents.forEach((v,i)=>match(i,new Set()));let touch=0;for(let i=0;i<m.tents.length;i++)for(let j=0;j<i;j++)if(Math.max(...m.tents[i].map((v,k)=>Math.abs(v-m.tents[j][k])))===1)touch++;const total=m.g.join("").split("T").length-1;return [m.tents.length-owner.size,total-owner.size,touch].join(":");
}
