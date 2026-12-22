// Longitude seam cutter: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  const fmt=(x,y)=>x.toFixed(1)+","+y.toFixed(1);const [x0,y0]=m.vertices[0],parts=[fmt(x0,y0)];for(let i=1;i<m.vertices.length;i++){const [x,y]=m.vertices[i],[prev,py]=m.vertices[i-1];const d=x-prev;if(Math.abs(d)>180){const dx=d>0?d-360:d+360;const edge=d>0?m.left:m.right,other=d>0?m.right:m.left;const lat=(py+y)/2;parts.push(fmt(edge,lat)+"/"+fmt(other,lat));}parts.push(fmt(x,y));}return parts.join(" ");
}
