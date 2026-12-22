// Quarto trait line: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  if(!m.valid)return "invalid";const chosen=m.idx.map(i=>m.parts[i]);const marks=[];for(let i=0;i<chosen[0].length;i++){const bit=chosen[0][i];if(chosen.every(s=>s[i]===bit)&&bit==="1")marks.push(i+"="+bit);}return marks.join(" ")||"-";
}
