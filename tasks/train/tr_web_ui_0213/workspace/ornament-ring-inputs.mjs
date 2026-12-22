// Input notation for Школа форшлага.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const tones=nums(a), groups=words(b).map(w=>{const [key,list]=w.split(":");return [Number(key)-1,list.split(",").map(v=>Math.abs(Number(v)))];});return {tones,groups};
}
