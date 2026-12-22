// Handed cue fan: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  return m.keys.map(({n,hand},i)=>{if(!n)return "rest";const cap=m.limits[0][hand==="L"?0:1];return n<=cap?hand+n:"miss";}).join(" ");
}
