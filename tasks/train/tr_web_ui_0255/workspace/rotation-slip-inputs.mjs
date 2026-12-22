// Input notation for Volleyball rotation slip.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const [initial,...rallies]=words(b);return {team:words(a),serving:true,rallies};
}
