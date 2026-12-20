'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  let total=0,last=null;
  for(const [op,v] of source){
   if(op==='cut'){last=null;total=0;continue;}
   if(!/^[A-D][1-4]$/.test(v))continue;
   if(last)total+=Math.abs(v.charCodeAt(0)-last.charCodeAt(0))+Math.abs(+v[1]-Number(last[1]));
   last=v;
  }
  return total+' @ '+(last||'-');
}

if (typeof module !== 'undefined') module.exports = { calculate };
