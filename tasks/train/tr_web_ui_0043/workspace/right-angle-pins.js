'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  const exact=/^([A-D])([1-4])$/.exec(setting);
  if(!exact&&setting!=='every')return 'invalid';
  const at=exact?(+exact[2]-1)*4+exact[1].charCodeAt(0)-65:-1;
  let count=0;
  for(const i of source){
   if(exact&&i!==at)continue;
   const row=source.filter(j=>j!==i&&(j>>2)===(i>>2)).length;
   const col=source.filter(j=>j!==i&&j%4===i%4).length;
   count+=Math.min(row,col);
  }
  return String(count);
}

if (typeof module !== 'undefined') module.exports = { calculate };
