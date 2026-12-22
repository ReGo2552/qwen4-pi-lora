// Input notation for Predictive keypad proofs.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const bands=["abc","def","ghi","jkl","mno","pqrs","tuv","wxyz"];return {entries:words(a).map(k=>{const [w,score]=k.split(":");return {w,score:+score,d:[...w].map(c=>String(2+bands.findIndex(g=>g.includes(c)))).join("")};}),q:b.trim()};
}
