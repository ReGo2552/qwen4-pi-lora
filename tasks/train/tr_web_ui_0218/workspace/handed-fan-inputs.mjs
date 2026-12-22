// Input notation for Handed cue fan.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const keys=nums(a);const limits=words(b).map(pair=>pair.split(":").map(Number));return {keys:keys.map(k=>({n:Math.abs(k),hand:k<0?"R":"L"})),limits};
}
