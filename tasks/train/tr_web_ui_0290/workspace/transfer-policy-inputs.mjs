// Input notation for Политика DropEffect.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const source=a.trim();const options=source==="all"||source==="uninitialized"?["copy","move","link"]:((source.match(/copy|move|link/gi)||[]).map(v=>v));const probes=words(b).map(s=>{const [allowed,pick]=s.split(">");return {allowed:allowed.split("+"),pick};});return {options,probes};
}
