'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  const p=Number(source),h=Number(setting);if(!source||!setting||p<0||p>100||h<0||h>100)return 'invalid';
  const t=p/100;
  return ((1-t)*t*h+100*t*t).toFixed(1)+'%';
}

if (typeof module !== 'undefined') module.exports = { calculate };
