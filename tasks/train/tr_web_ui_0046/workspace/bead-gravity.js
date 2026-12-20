'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  if(!['up','down'].includes(setting))return 'invalid';
  const heights=[0,0,0,0];for(const i of source)heights[i%4]++;
  const pos=[];
  for(let y=0;y<4;y++)for(let x=0;x<4;x++){
   if(setting==='up'?y<heights[x]:y>4-heights[x])pos.push(String.fromCharCode(65+x)+(y+1));
  }
  return pos.join(' ')||'empty';
}

if (typeof module !== 'undefined') module.exports = { calculate };
