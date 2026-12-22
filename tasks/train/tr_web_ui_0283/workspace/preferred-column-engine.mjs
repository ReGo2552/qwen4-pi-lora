// Вертикальный курсор: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  let r=0,p=m.goal,target=p;const out=[];for(const k of m.keys){if(k==="D"||k==="U"){r=Math.min(m.lines.length-1,Math.max(0,r+(k==="D"?1:-1)));p=Math.min(target,m.lines[r].length);target=p;}else{p=Math.min(m.lines[r].length,Math.max(0,p+(k==="R"?1:-1)));target=p;}out.push(r+":"+p);}return out.join(" ");
}
