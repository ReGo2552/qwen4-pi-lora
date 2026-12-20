'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  const step=Number(setting);if(!Number.isInteger(step)||step<1||step>4)return 'invalid';
  const prev=step-1,next=step,set=new Set(source),on=[],off=[],tie=[];
  for(let row=0;row<4;row++){
   const a=set.has(row*4+prev), b=set.has(row*4+next),voice='CEGB'[row];
   if(a&&b)tie.push(voice);else if(b)on.push(voice);else if(a)off.push(voice);
  }
  return 'on:'+(on.join('')||'-')+' / off:'+(off.join('')||'-')+' / tie:'+(tie.join('')||'-');
}

if (typeof module !== 'undefined') module.exports = { calculate };
