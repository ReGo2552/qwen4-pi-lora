// Input notation for Секундомер эстафеты.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const taps=nums(a);return {taps,keys:nums(b).map(n=>n)};
}
