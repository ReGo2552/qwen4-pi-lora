// Stable gutter preview: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  const w=m.reserved?m.bar:0;const left=0;return left+":"+(m.width-w);
}
