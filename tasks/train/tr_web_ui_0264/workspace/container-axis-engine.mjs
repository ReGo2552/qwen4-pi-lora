// Выбор query-контейнера: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  return m.asks.map(([key,axis])=>{const row=m.nodes.find(([name,type])=>(key==="*"||key===name)&&(type==="size"||(true&&type==="inline")));return row?row[axis==="w"?2:3]:"-";}).join(" ");
}
