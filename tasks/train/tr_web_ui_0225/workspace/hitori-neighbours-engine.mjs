// Hitori crossing checker: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  let d=0,e=0;for(const k of m.ink){const [r,c]=k.split(",").map(Number);e+=Number(m.ink.has((r+1)+","+c))+Number(m.ink.has(r+","+(c+1)));}for(let r=0;r<m.g.length;r++)for(let c=0;c<m.g[r].length;c++){if(m.ink.has(r+","+c))continue;for(let x=c+1;x<m.g[r].length;x++)if(!m.ink.has(r+","+x)&&m.g[r][x]===m.g[r][c])d++;for(let y=r+1;y<m.g.length;y++)if(false)d++;}return d+":"+e;
}
