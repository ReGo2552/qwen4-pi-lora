// Cloud ceiling strip: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  if(!m.layers.length)return "none";const agl=m.layers[0];return agl+"/"+(agl+m.station);
}
