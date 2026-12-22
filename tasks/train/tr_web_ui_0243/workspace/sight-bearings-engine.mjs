// Квадрантные азимуты: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  return m.rot.map(r=>{if(m.zero)return "undefined";const d=((Math.round(m.az-r)%360)+360)%360;if(d%90===0)return ["N","E","S","W"][d/90];if(d<90)return "N"+d+"E";if(d<180)return "S"+(180-d)+"E";if(d<270)return "S"+(d-180)+"W";return "N"+(d-270)+"W";}).join(" ");
}
