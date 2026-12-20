'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  const m=/^([A-D])([1-4])$/.exec(setting);if(!m)return 'invalid';
  const x=m[1].charCodeAt(0)-65,y=Number(m[2])-1,stops=new Set(source);
  if(stops.has(y*4+x))return 'covered';
  let lit=0;
  for(const [dx,dy] of [[0,1],[0,-1],[1,0],[-1,0]]){
   for(let a=x+dx,b=y+dy;a>=0&&a<4&&b>=0&&b<4;a+=dx,b+=dy){
     if(stops.has(b*4+a))continue;
     lit++;
   }
  }
  return String(lit);
}

if (typeof module !== 'undefined') module.exports = { calculate };
