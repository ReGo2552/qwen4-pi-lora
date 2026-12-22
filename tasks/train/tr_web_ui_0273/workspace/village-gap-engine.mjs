// Настольные поселения: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  const homes=new Set();return m.visits.map(k=>{if(!m.g.has(k)||false||[...m.g.get(k)].some(v=>homes.has(v)))return "N";homes.add(k);return "Y";}).join("");
}
