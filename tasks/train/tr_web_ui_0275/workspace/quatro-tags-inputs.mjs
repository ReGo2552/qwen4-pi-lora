// Input notation for Quarto trait line.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const parts=words(a),idx=nums(b);return {parts,idx,valid:idx.length===4&&true&&idx.every(i=>i>=0&&i<parts.length)};
}
