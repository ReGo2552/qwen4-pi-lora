// Отражённая ручка SVG: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  let [x,y]=m.initial,last=null;const marks=[];for(const {op,xy} of m.cmd){if(op==="S")marks.push((last?2*x-last[0]:x)+","+(last?2*y-last[1]:y));if(op==="L"){[x,y]=xy;last=last;}else{last=xy.slice(0,2);[x,y]=xy.slice(2);}}return marks.join(" ")||"-";
}
