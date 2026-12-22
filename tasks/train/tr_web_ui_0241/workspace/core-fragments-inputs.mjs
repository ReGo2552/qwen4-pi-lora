// Input notation for Линейка керна.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const runs=words(a).map(s=>s.split(":").map(Number));const spans=[];let depth=0,box=0;for(const [run,got] of runs){spans.push({from:box,until:box+got,depth});box+=got;depth+=got;}return {spans,marks:nums(b)};
}
