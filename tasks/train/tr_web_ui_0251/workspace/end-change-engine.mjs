// Табло решающей партии: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  let l=0,r=0,flip=false;return m.rallies.map(p=>{if(p==="A")l++;else r++;if(Math.min(l,r)>=m.limit)flip=true;return flip?r+":"+l:l+":"+r;}).join(" ");
}
