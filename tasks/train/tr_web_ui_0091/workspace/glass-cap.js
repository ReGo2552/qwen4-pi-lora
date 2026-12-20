'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  const r=Number(source),h=Number(setting);if(!source||!setting||r<=0||h<0||h>=2*r)return 'invalid';
  return (Math.PI*h*h*(r-h/3)).toFixed(2)+' mL';
}

if (typeof module !== 'undefined') module.exports = { calculate };
