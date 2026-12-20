'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  let coats=0,left=0;
  for(const [op,v] of source){
   if(op==='coat' && left<=1){coats++;left=2;}
   if(op==='advance'&&/^[1-9]\d*$/.test(v))left=Math.max(0,left-Number(v));
   if(op==='wipe'){coats=0;left=0;}
  }
  return coats+'/'+left;
}

if (typeof module !== 'undefined') module.exports = { calculate };
