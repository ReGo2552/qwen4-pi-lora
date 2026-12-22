// Input notation for Плашечные краски.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const plates=[...a.trim()]; const commands=words(b).map(x=>{
   const [op,ink]=x.split(":"); return {op,inks:[...ink].filter(c=>c!=="-")};
  });
  return {plates,commands};
}
