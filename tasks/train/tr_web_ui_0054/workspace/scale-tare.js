'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  let raw=0,offset=0;
  for(const [op,v] of source){
   if(op==='raw'&&/^\d+$/.test(v))raw=Number(v);
   if(op==='tare')offset+=raw;
   if(op==='untare')offset=0;
  }
  return (raw-offset)+' g';
}

if (typeof module !== 'undefined') module.exports = { calculate };
