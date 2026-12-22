// Редактор доступного имени: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  function name(k,trail){if(trail.has(k)||!m.map.has(k))return "";const text=m.map.get(k);if(typeof text==="string")return text;const path=new Set(trail);path.add(k);return Array.from(new Set(text)).map(next=>name(next,path)).filter(Boolean).join(" ");}return m.queries.map(k=>name(k,new Set())||"-").join("/");
}
