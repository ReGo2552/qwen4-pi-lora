// Input notation for Стол ручных колокольчиков.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const row=[...a.trim()],stages=words(b).map(token=>new Set(token==="x"?[]:[...token].map(c=>Number(c))));return {row,stages};
}
