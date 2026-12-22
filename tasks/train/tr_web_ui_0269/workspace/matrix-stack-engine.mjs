// Стек трансформаций Canvas: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  let M=[1,1,0,0];const stack=[],points=[];for(const {op,n:[a,b]} of m.events){if(op==="save")stack.push(M.slice());if(op==="restore"&&stack.length)M=stack.pop();if(op==="s"){M[0]*=a;M[1]*=b;}if(op==="t"){M[2]+=a;M[3]+=b*M[1];}if(op==="mark")points.push((m.x*M[0]+M[2])+","+(m.y*M[1]+M[3]));}return points.join(" ");
}
