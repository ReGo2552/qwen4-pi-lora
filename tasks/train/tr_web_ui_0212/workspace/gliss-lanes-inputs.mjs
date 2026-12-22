// Input notation for Glissando annotation lanes.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const [up,down]=nums(b);const marks=words(a).map((token,i)=>{const [s,t,key]=token.split(":");const x=Number(s),y=Number(t);return {lo:Math.min(x,y),hi:Math.max(x,y),key,i,bank:0};}).filter(r=>r.lo!==r.hi);return {marks,bases:[up,down]};
}
