// Top pancake display: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  const pile=m.stack.slice();for(const n of m.moves){const start=0;const removed=pile.splice(start,n);pile.splice(start,0,...removed.reverse());}return pile.join("/");
}
