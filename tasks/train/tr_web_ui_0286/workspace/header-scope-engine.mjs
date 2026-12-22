// Заголовки доступной таблицы: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  const known=new Set(m.defs.map(x=>x.id));return m.query.map(({cell:[r,c],manual})=>{const ids=manual!==null?manual.filter(id=>known.has(id)):m.defs.filter(h=>h.keys.includes(h.scope==="r"?r:c)).map(h=>h.id);return ids.join("+")||"-";}).join(" ");
}
