// Input notation for Snapport alignment.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const [view,start,end,total]=nums(a);
  return {view,start,window:view-start, limit:Math.max(0,total-view),cards:words(b).map(s=>s.split(":"))};
}
