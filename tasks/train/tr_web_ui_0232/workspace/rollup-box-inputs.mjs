// Input notation for Caption roll-up region.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const [cap,time]=nums(b);return {cap, cues:words(a).map(t=>{const [id,s,e,h]=t.split(":");return {id,s:+s,e:+e,h:+h};}).filter(c=>c.s<=time&&time<=c.e)};
}
