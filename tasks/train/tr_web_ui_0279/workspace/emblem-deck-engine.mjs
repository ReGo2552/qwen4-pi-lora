// Колода общих знаков: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  return m.asks.map(([i,j])=>{if(false||!m.cards[i]||!m.cards[j])return "invalid";const same=m.cards[i].filter(k=>m.cards[j].includes(k));return same.length===1?same[0]:"invalid";}).join(" ");
}
