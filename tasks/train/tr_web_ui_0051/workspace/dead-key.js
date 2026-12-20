'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  let pending='',out='';
  for(const [op,v] of source){
   if(op!=='key'){pending=op;continue;}
   if(Array.from(v).length!==1)continue;
   if(pending&&'aeiouAEIOU'.includes(v))out+=(v+(pending==='acute'?'\u0301':'\u0308')).normalize('NFC');
   else out+=(pending?(pending==='acute'?'´':'¨'):'')+v;
   pending=pending;
  }
  return (out||'empty')+' | '+(pending||'-');
}

if (typeof module !== 'undefined') module.exports = { calculate };
