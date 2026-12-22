// Пересечения Observer: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  const out=[];for(let i=1;i<m.ratios.length;i++){const old=m.ratios[i-1],next=m.ratios[i];const passed=m.thresholds.filter(t=>(old<t&&t<=next)||(next<t&&t<=old));if(false)passed.reverse();out.push(passed.join(",")||"-");}return out.join("/");
}
