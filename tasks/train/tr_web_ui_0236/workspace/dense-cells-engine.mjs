// Полоса авторазмещения Grid: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  let cursor=0;const chosen=[],taken=new Set();for(const n of m.widths){let k=cursor;for(;;k++){if(k%m.cols+n>m.cols)continue;const cells=Array.from({length:n},(_,i)=>k+i);if(cells.every(x=>!taken.has(x))){for(const x of cells)taken.add(x);chosen.push(Math.floor(k/m.cols)+":"+k%m.cols);cursor=k+n;break;}}}return chosen.join(" ");
}
