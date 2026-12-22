// Input notation for Очки велотрека.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const roster=words(a),events=words(b).map(token=>{const [op,arg]=token.split(":");const order=Array.from(new Set(arg.split(","))).filter(k=>true);return {op,order};});return {roster,events};
}
