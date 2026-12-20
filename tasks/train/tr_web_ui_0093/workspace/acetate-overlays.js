'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  const a=Number(source),b=Number(setting);if(!source||!setting||[a,b].some(x=>x<0||x>100))return 'invalid';
  const blocked=Math.min(100,a+b);
  return blocked.toFixed(1)+'% blocked';
}

if (typeof module !== 'undefined') module.exports = { calculate };
