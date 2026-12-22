// Predictive keypad proofs: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  return m.entries.filter(r=>r.d.length===m.q.length&&[...m.q].every((c,i)=>c==="?"||c===r.d[i])).sort((x,y)=>x.score-y.score).map(r=>r.w).join(",")||"-";
}
