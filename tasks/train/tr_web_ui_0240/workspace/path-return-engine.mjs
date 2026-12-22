// Текущая точка контура: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  let [x,y]=m.start,[sx,sy]=m.start;const positions=[];for(const [op,u,v] of m.commands){if(op==="M"){x=u;y=v;sx=m.start[0];sy=m.start[1];}if(op==="l"){x+=u;y+=v;}if(op==="h")x+=u;if(op==="v")y+=u;if(op==="z"){x=sx;y=sy;}positions.push(x+","+y);}return positions.join(" ");
}
