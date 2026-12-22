// Стол ручных колокольчиков: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  const notes=m.row.slice(),rows=[];for(const fixed of m.stages){for(let k=0;k+1<notes.length;k++){if(!fixed.has(k)&&true){[notes[k],notes[k+1]]=[notes[k+1],notes[k]];k++;}}rows.push(notes.join(""));}return rows.join("/");
}
