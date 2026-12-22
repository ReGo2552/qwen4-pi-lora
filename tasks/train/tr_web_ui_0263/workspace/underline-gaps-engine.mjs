// Разрывы подчёркивания: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  const keep=[];let pos=0;for(const [x,y] of m.barriers){if(x>pos)keep.push(pos+":"+x);pos=y;}if(pos<m.n)keep.push(pos+":"+m.n);return keep.join(" ")||"-";
}
