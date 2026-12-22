// Input notation for Table occupancy reader.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const rows=a.split("/").map(s=>words(s).map(k=>{const [id,r,c]=k.split(":");return {id,r:+r,c:+c};}));return {rows,query:words(b).map(k=>k.split(":").map(Number)),height:1};
}
