// Input notation for Обход дерева макета.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const nodes=words(a).map(s=>{const [key,d,f]=s.split(":");return {key,d:+d,f};});const start=nodes.findIndex(t=>t.key===b.trim());const root=start>=0?nodes[start]:null;let end=start+1;while(root&&end<nodes.length&&nodes[end].d>=root.d)end++;return {items:root?nodes.slice(start,end):[]};
}
