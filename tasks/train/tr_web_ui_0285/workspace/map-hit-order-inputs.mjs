// Input notation for Clickable image regions.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const bounds=words(a).map(s=>{const [id,coords]=s.split(":");const [x,y,p,q]=coords.split(",").map(Number);return {id,l:x,r:Math.max(x,p),t:Math.min(y,q),b:Math.max(y,q)};});return {bounds,points:words(b).map(w=>w.split(",").map(Number))};
}
