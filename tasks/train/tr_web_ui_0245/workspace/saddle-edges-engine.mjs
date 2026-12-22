// Contour-cell connector: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  const names="NESW";const cross=[0,1,2,3].filter(i=>m.flags[i]!==m.flags[(i+1)%4]);if(!cross.length)return "-";if(cross.length===2)return cross.map(i=>names[i]).join("");const around=m.mean>=m.level;return m.flags.flatMap((f,i)=>f===around?[names[(i+3)%4]+names[i]]:[]).join(" ");
}
