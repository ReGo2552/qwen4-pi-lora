// Проба пунктира: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  const period=m.pattern.reduce((a,b)=>a+b,0);
  return m.at.map(x=>{
    let p=((x%period)+period)%period;
    for(let i=0;i<m.pattern.length;i++){
      if(p<=m.pattern[i]) return i%2?".":"#";
      p-=m.pattern[i];
    }
    return "?";
  }).join("");
}
