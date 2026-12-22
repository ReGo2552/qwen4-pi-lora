// Input notation for Тактовый знаменатель.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const [beat,...notes]=nums(a);const marks=words(b);return {parts:notes.map((n,i)=>({len:beat/n*(marks[i]==="d"?1.5:1),tie:marks[i].includes("t")}))};
}
