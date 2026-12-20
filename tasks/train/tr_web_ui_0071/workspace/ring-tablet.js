'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  let p=0;const face=Array(8).fill('.');
  for(const [op,v] of source){
   if(op==='step'&&/^[+-]?\d+$/.test(v))p=((p+Number(v))%8+0)%8;
   if(op==='inscribe'&&Array.from(v).length===1&&v!=='.'){face[p]=v;p=(p+1)%8;}
   if(op==='rub')face[p]='.';
  }
  return face.join('')+' @ '+(p+1);
}

if (typeof module !== 'undefined') module.exports = { calculate };
