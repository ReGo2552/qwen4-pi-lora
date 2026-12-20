'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  const i=Number(source),level=Number(setting);
  if(!source||!setting||!Number.isInteger(i)||i<0||i>15||!Number.isInteger(level)||level<0||level>16)return 'invalid';
  const threshold=[0,8,2,10,12,4,14,6,3,11,1,9,15,7,13,5][i];
  return (level>=threshold?'ink':'paper')+' @ '+threshold;
}

if (typeof module !== 'undefined') module.exports = { calculate };
