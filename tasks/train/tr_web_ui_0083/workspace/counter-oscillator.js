'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  const a=Number(source),phase=Number(setting);if(!(a>0)||setting==='')return 'invalid';
  const x=a*Math.cos(phase);
  return (Math.abs(x)<0.005?0:x).toFixed(2)+' mm';
}

if (typeof module !== 'undefined') module.exports = { calculate };
