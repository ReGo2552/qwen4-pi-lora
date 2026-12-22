// Фонетические надстрочники: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  let at=0;const blocks=[];for(const {n,t} of m.spans){if(!n||at>=m.terms.length)continue;const chunk=m.terms.slice(at,at+n);blocks.push(t+"["+chunk.join("+")+"]");at+= 1;}if(at<m.terms.length)blocks.push("_["+m.terms.slice(at).join("+")+"]");return blocks.join(" ");
}
