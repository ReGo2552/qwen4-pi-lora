'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  const a=Number(source),b=Number(setting);if(!(a>0&&b>0))return 'invalid';
  if(a===b)return 'no bands';
  return (25.4/(a-b)).toFixed(3)+' mm';
}

if (typeof module !== 'undefined') module.exports = { calculate };
