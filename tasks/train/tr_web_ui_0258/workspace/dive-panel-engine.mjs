// Diving panel card: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  const core=m.scores.slice(m.trim,m.scores.length-m.trim);return core.length?(new Set(core).size*m.degree/100).toFixed(2):"void";
}
