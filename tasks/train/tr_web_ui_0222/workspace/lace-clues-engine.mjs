// Slitherlink clue inspector: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  const values=[];m.board.forEach((row,r)=>row.forEach((v,c)=>{if(v===".")return;const around=["H:"+r+":"+c,"H:"+(r+1)+":"+c,"V:"+r+":"+c,"V:"+r+":"+(c+1)];values.push(m.edges.filter(e=>around.includes(e)).length+Number(v)); }));return values.join(" ");
}
