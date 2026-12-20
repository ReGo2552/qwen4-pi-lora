'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  const row=Number(setting)-1;if(!Number.isInteger(row)||row<0||row>3)return 'invalid';
  const on=new Set(source),runs=[];let current=0;
  for(let c=0;c<4;c++){
   if(c<4 && on.has(4*row+c))current++;
   else if(current){runs.push(current);current=0;}
  }
  return runs.join('+')||'rest';
}

if (typeof module !== 'undefined') module.exports = { calculate };
