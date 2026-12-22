// Input notation for Вложенные окна.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const [focus,...order]=words(a);return {focus,order,events:words(b).map(t=>{const [type,key]=t.split(":");return {type,key:(key||"").toUpperCase()};})};
}
