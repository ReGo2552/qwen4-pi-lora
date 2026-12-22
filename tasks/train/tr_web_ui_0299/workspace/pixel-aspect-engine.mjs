// Квадратный пиксель: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  const pixels=m.height*m.ratio;return (2*Math.floor(pixels/2))+"x"+m.height;
}
