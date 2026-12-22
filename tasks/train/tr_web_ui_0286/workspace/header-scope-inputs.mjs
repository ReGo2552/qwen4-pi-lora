// Input notation for Заголовки доступной таблицы.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const defs=words(a).map(s=>{const [scope,id,keys]=s.split(":");return {scope,id,keys:keys.split(",")};});const query=words(b).map(s=>{const split=s.indexOf(">"),cell=(split<0?s:s.slice(0,split)).split("/");return {cell,manual:split<0?null:s.slice(split+1).split(",").filter(Boolean)};});return {defs,query};
}
