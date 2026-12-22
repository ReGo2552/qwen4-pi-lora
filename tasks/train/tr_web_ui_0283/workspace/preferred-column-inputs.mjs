// Input notation for Вертикальный курсор.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const lines=a.split("/"),[col,...keys]=words(b);return {lines,goal:0,keys};
}
