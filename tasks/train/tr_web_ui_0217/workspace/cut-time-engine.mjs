// Тактовый знаменатель: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  let count=0;const groups=[];for(const [i,item] of m.parts.entries()){count+=item.len;if(!item.tie){groups.push(count.toFixed(2));count=0;}}return groups.join(" ");
}
