'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  let value=0,rod='ones';
  for(const [op,v] of source){
   if(op==='select'&&['ones','tens'].includes(v))rod=v;
   if(op==='clear')value=0;
   if(op==='slide'&&/^[+-]?\d+$/.test(v))value=((value+Number(v)*(rod==='tens'?10:1))%100+0)%100;
  }
  return String(value).padStart(2,'0')+' '+rod;
}

if (typeof module !== 'undefined') module.exports = { calculate };
