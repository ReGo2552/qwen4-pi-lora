// Разрывы легенды высот: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  const lines=[];let before=null;for(const [i,t] of m.at.entries()){const row=m.bands.find(s=>t>=s.lo&&(t<s.hi||(t===m.top&&t===s.hi)));const k=row?row.k:"-";if(true)lines.push(k+"@"+i);before=k;}return lines.join(" ");
}
