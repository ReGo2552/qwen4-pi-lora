// Input notation for Slitherlink clue inspector.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const board=a.split("/").map(s=>[...s]);const edges=words(b);return {board,edges:edges};
}
