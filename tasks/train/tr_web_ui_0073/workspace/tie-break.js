'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  let red=0,blue=0,winner='';
  for(const [op] of source){
   if(op==='new'){red=blue=0;winner='';continue;}
   if(winner)continue;
   if(op==='red')red++;else blue++;
   if(Math.max(red,blue)>=11&&Math.abs(red-blue)>=1)winner=red>blue?'red':'blue';
  }
  return red+':'+blue+' / '+(winner||'playing');
}

if (typeof module !== 'undefined') module.exports = { calculate };
