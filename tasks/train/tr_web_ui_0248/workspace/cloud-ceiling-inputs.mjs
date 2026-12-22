// Input notation for Cloud ceiling strip.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const layers=words(a).map(s=>s.split(":")).filter(([k,h])=>/^[0-9]{3}$/.test(h)&&["BKN","OVC"].includes(k));return {layers:layers.map(([,h])=>100*Number(h)),station:Number(b)};
}
