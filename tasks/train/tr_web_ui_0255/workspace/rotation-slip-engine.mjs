// Volleyball rotation slip: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  let serving=m.serving;const pos=m.team.slice();return m.rallies.map(w=>{if(w==="OUR"&&!serving){pos.unshift(pos.pop());}serving=w==="OUR";return pos[0];}).join(" ");
}
