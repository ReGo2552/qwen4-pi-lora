'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  const f=Number(source),ms=Number(setting);
  if(!(f>0&&ms>0))return 'invalid';
  return Math.log2(f*f/(ms/100)).toFixed(2)+' EV';
}

if (typeof module !== 'undefined') module.exports = { calculate };
