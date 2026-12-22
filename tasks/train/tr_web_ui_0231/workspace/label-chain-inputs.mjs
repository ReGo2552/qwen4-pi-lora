// Input notation for Редактор доступного имени.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const map=new Map(words(a).map(k=>{const [key,val]=k.split("=");return [key,val.startsWith("@")?val.slice(1).split(","):val];}));return {map,queries:words(b)};
}
