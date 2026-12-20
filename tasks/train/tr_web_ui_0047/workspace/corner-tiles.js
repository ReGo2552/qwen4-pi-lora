'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  const k=setting==='convex'?1:setting==='concave'?3:0;if(!k)return 'invalid';
  const on=new Set(source);let count=0;
  for(let y=0;y<=4;y++)for(let x=0;x<4;x++){
   let n=0;for(const dx of [-1,0])for(const dy of [-1,0]){const a=x+dx,b=y+dy;if(a>=0&&a<4&&b>=0&&b<4&&on.has(4*b+a))n++;}
   if(n===k)count++;
  }
  return String(count);
}

if (typeof module !== 'undefined') module.exports = { calculate };
