'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  const bins=Array(6).fill(1);let bag=0;
  for(const [op,v] of source){
   if(!/^[1-6]$/.test(v))continue;const i=+v-1,n=bins[i];bins[i]=0;
   if(op==='scoop'){bag+=n;continue;}
   for(let k=1;k<=n;k++)bins[(i+k-1)%6]++;
  }
  return bins.join(' ')+' / '+bag;
}

if (typeof module !== 'undefined') module.exports = { calculate };
