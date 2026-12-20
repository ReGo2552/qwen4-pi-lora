'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  const m=/^([A-D])([1-4])$/.exec(setting);if(!m)return 'invalid';
  const x=m[1].charCodeAt(0)-65,y=+m[2]-1,used=new Set();
  for(const i of source){const a=i%4,b=i>>2;if(i>=0&&(a===x||b===y))used.add((a+b)%4+1);}
  return [1,2,3,4].filter(k=>!used.has(k)).join(',')||'none';
}

if (typeof module !== 'undefined') module.exports = { calculate };
