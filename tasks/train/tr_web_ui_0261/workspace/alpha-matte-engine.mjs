// Маска непрозрачности: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  return m.src.map((x,i)=>{const y=m.dst[i];if(m.op==="in")return Math.round(x*y/100);const keep=x*(100-y)/100;return Math.round(keep+(m.op==="xor"?y:0));}).join(" ");
}
