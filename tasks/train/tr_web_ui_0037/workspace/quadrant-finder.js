'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  const k=Number(setting);if(!Number.isInteger(k)||k<0||k>4)return 'invalid';
  const on=new Set(source),found=[];
  for(let y=0;y<3;y++)for(let x=0;x<3;x++){
   const base=y*4+x,amount=[0,1,4,4].filter(d=>on.has(base+d)).length;
   if(amount===k)found.push(String.fromCharCode(65+x)+(y+1));
  }
  return found.join(' ')||'none';
}

if (typeof module !== 'undefined') module.exports = { calculate };
