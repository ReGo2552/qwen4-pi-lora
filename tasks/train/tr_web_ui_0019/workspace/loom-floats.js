'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  if(!/^[UD]*$/.test(source)||!/^[UD]$/.test(setting))return 'invalid';
  let len=0,best=0,start=0;
  for(let i=0;i<source.length;i++){
   len=source[i]===setting?len+1:0;
   if(len>=best && len>0){best=len;start=i-len+2;}
  }
  return best?best+'@'+start:'none';
}

if (typeof module !== 'undefined') module.exports = { calculate };
