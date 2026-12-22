// Input notation for Режим заливки.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const events=words(a).map(s=>s.split(":").map(Number));const [mode,...points]=words(b);
  return {events:events.map(([x,d])=>[x,Math.abs(d)]),mode,points:points.map(Number)};
}
