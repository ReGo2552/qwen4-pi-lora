'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  let mask=0;const line=[];
  const symbol=m=>Array.from({length:6},(_,i)=>m&(1<<i)?String(i+1):'').join('')||'0';
  for(const [op,v] of source){
   if(op==='dot' && /^[1-6]$/.test(v))mask|=1<<(Number(v)-1);
   if(op==='advance'){line.push(symbol(mask)); mask=0;}
   if(op==='erase')mask=0;
  }
  return (line.join('.')||'-')+' | '+symbol(mask);
}

if (typeof module !== 'undefined') module.exports = { calculate };
