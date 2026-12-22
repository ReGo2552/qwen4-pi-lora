// Адреса текстурной строки: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  const n=m.tex.length;return m.idx.map(k=>{const size=m.mode==="mirror"?2*n:n;const p=((k%size)+size)%size;const index=m.mode==="clamp"?Math.max(0,Math.min(n-1,k)):p<n?p:Math.max(0,2*n-2-p);return m.tex[index];}).join("/");
}
