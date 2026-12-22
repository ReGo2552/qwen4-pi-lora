// Input notation for Фонетические надстрочники.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const terms=words(a),spans=words(b).map(x=>{const [n,t]=x.split(":");return {t,n:n==="*"?Infinity:Math.abs(Number(n))};});return {terms,spans};
}
