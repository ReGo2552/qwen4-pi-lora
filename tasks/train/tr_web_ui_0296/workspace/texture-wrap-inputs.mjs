// Input notation for Адреса текстурной строки.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const tex=words(a);const [mode,...idx]=words(b);return {tex,mode,idx:idx.map(s=>Math.abs(Number(s)))};
}
