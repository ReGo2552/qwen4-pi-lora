// Input notation for Diving panel card.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const [degree,trim]=nums(b);return {scores:nums(a).sort((a,b)=>String(a).localeCompare(String(b))),degree,trim};
}
