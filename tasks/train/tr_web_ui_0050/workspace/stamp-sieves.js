'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  const m=/^([124]),([124])$/.exec(setting);if(!m)return 'invalid';
  const w=+m[1],h=+m[2],on=new Set(source);
  for(let i=0;i<16;i++){
   const x=i%4,y=i>>2,origin=4*(y%w)+(x%h);
   if(on.has(i)!==on.has(origin))return String.fromCharCode(65+x)+(y+1);
  }
  return 'periodic';
}

if (typeof module !== 'undefined') module.exports = { calculate };
