// Input notation for Longitude seam cutter.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const right=Number(b),left=right-360;const vertices=words(a).map(s=>s.split(":").map(Number)).map(([x,y])=>[ x,y]);return {right,left,vertices};
}
