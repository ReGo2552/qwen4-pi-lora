// Input notation for Service court register.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const [x,y]=nums(a);return {counts:[x,y],wins:words(b).filter(w=>w==="B")};
}
