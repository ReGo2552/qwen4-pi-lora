// Caption roll-up region: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  const all=m.cues.flatMap(c=>Array.from({length:c.h},(_,i)=>c.id+"."+(i+1)));return (m.cap?all.slice(0,m.cap):[]).join(" ")||"-";
}
