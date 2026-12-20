'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  let floor=1,open=false,rings=0;
  for(const [op,v] of source){
   if(op==='open')open=true;if(op==='close')open=false;
   if(op==='move'&&!open&&/^[1-5]$/.test(v))floor=+v;
   if(op==='ring'&&floor===1||open)rings++;
  }
  return [floor,open?'open':'shut',rings].join('/');
}

if (typeof module !== 'undefined') module.exports = { calculate };
