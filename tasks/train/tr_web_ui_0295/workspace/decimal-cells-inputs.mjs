// Input notation for Tabular decimal guide.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const items=words(a).map(t=>{const i=t.search(/[.]/);return {text:t,at:i>=0?i:t.length};});return {items,goal:Number(b)};
}
