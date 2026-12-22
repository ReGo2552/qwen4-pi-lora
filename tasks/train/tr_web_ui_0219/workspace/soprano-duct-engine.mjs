// Каденции фраз: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  let start=0,walk=0;const result=[];for(let i=0;i<m.pitches.length;i++){if(i>start)walk+=m.pitches[i]-m.pitches[i-1];if(m.breaks.has(i)||i===m.pitches.length-1){result.push(m.pitches[start]+">"+m.pitches[i]+":"+walk);start=i+1;walk=0;}}return result.join(" ");
}
