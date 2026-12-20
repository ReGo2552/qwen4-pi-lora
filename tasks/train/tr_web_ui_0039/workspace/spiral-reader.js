'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  if(!['forward','reverse'].includes(setting))return 'invalid';
  const order=[0,1,2,3,7,11,15,14,13,12,8,4,5,6,10,9];
  if(setting==='forward')order.reverse();
  const marked=new Set(source);
  return order.flatMap((id,n)=>marked.has(id)?[n+1]:[]).join(',')||'none';
}

if (typeof module !== 'undefined') module.exports = { calculate };
