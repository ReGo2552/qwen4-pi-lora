'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  let front=true,angle=0;
  for(const [op] of source){
   if(op==='turn')angle=(angle+1)%4;
   if(op==='flip'){front=!front;angle=(angle+2)%4;}
  }
  return (front?'front ':'back ')+'NESW'[angle];
}

if (typeof module !== 'undefined') module.exports = { calculate };
