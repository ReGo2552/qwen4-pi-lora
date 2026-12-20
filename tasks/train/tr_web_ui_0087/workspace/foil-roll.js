'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  const d=Number(source),g=Number(setting);if(d<20||!(g>0))return 'invalid';
  const length=Math.PI*((d-20)*(d-20))/(4*g*1000);
  return length.toFixed(3)+' m';
}

if (typeof module !== 'undefined') module.exports = { calculate };
