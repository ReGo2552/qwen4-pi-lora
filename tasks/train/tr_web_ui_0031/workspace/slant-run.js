'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  const dir=setting==='rising'?-1:setting==='falling'?1:0;if(!dir)return 'invalid';
  const set=new Set(source);let best=0;
  for(const i of source){
   let x=i%4,y=i>>2,n=0;
   while(y<4&&set.has(4*y+x)){n++;x+=dir;y++;}
   best=Math.max(best,n);
  }
  return String(best);
}

if (typeof module !== 'undefined') module.exports = { calculate };
