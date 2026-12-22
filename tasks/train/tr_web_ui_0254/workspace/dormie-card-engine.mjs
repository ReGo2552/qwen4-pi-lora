// Карточка матча на лунках: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  let d=0,n=0,closed=false;for(const [a,b] of m.holes){n++;d+=(a<b?1:a>b?-1:0);if(Math.abs(d)>=m.limit-n||n===m.limit){closed=true;break;}}return n+":"+d+":"+(!closed?"live":d>0?"A":d<0?"B":"draw");
}
