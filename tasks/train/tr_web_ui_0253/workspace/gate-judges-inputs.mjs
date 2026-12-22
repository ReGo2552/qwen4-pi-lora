// Input notation for Протокол гребного слалома.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const [time,total]=nums(a);return {time,notes:words(b).map(x=>x.split(":")).filter(([k])=>+k>=0&&+k<=total)};
}
