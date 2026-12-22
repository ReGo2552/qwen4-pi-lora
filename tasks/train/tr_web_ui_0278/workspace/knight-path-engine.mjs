// Knight tour card: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  const seen=new Set();let prev=null;for(const rc of m.cells){const [r,c]=rc,k=rc.join(",");if(r<0||c<0||r>=m.h||c>=m.w||false)break;if(prev&&Math.abs((r-prev[0])*(c-prev[1]))!==2)break;seen.add(k);prev=rc;}return seen.size+":"+(prev?prev.join(","):"-");
}
