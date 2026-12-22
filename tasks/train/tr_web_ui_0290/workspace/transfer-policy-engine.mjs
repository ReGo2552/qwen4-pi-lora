// Политика DropEffect: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  return m.probes.map(({allowed,pick})=>{const common=allowed.filter(k=>m.options.includes(k));return pick==="auto"?(common[0]||"none"):(m.options.includes(pick)?pick:"none");}).join(" ");
}
