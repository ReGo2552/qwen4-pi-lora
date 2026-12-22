// Рамка геоборда: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  let total=0;for(const [i,ring] of m.rings.entries()){let twice=0;for(let j=0;j<ring.length;j++){const [x,y]=ring[j],[u,v]=ring[(j+1)%ring.length];twice+=x*v-y*u;}total+=(i===0?1:-1)*twice/2;}return (total*m.unit).toFixed(1);
}
