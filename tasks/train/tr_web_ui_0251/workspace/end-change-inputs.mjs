// Input notation for Табло решающей партии.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  return {limit:Number(a),rallies:[...b.trim()].filter(k=>k==="A")};
}
