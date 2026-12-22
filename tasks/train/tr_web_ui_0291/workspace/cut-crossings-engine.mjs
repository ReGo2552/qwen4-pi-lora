// Нулевая точка монтажа: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  const choices=[];for(let i=1;i<m.samples.length;i++){const u=m.samples[i-1],v=m.samples[i];if(m.dir==="rising"?(u<0&&v>=0):(u>0&&v<=0))choices.push(i);}return choices.sort((x,y)=>Math.abs(x-m.at)-Math.abs(y-m.at)||y-x)[0]??"-";
}
