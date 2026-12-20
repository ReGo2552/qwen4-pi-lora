'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  let charge=3,mark='*',tape='';
  for(const [op,v] of source){
   if(op==='carve'&&Array.from(v).length===1)mark=v;
   if(op==='impression'&&charge>0){tape+=mark;charge--;}
   if(op==='refill'&&/^\d+$/.test(v))charge=Math.min(3,Number(v));
  }
  return (tape||'blank')+' / '+charge;
}

if (typeof module !== 'undefined') module.exports = { calculate };
