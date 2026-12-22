// Input notation for Выбор query-контейнера.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const nodes=words(a).map(w=>w.split(":"));return {nodes:nodes,asks:words(b).map(s=>s.split(":"))};
}
