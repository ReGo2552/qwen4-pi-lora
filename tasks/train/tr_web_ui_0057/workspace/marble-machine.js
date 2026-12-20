'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  let a=2,b=0,c=0;
  for(const [op] of source){
   if(op==='lift' && a>=2){a-=2;b++;c++;}
   if(op==='combine' && b>=1 || c>=1){b--;c--;a+=2;}
   if(op==='return' && c>=1){c--;b++;}
  }
  return [a,b,c].join(':');
}

if (typeof module !== 'undefined') module.exports = { calculate };
