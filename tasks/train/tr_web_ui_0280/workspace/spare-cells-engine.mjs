// Длина переносимой серии: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  const avail=m.empty-(m.target==="empty"?1:0);const limit=avail<0?0:(m.free+1)*2**m.empty;return m.req.map(n=>n>0&&n<=limit?"yes":"no").join(" ");
}
