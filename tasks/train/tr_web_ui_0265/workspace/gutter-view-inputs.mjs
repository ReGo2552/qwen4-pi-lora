// Input notation for Stable gutter preview.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const [width,bar,overflow]=nums(a);const [mode,side]=words(b);return {width,bar,side,reserved:overflow===1};
}
