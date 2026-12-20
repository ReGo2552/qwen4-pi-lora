'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  if(setting!=='rows' && setting!=='cols')return 'invalid';
  const bars=[0,0,0,0];
  for(const cell of source){const slot=setting==='rows'?cell%4:cell>>2;bars[slot]++;}
  return bars.map(v=>'|'.repeat(v)||'.').join(' / ');
}

if (typeof module !== 'undefined') module.exports = { calculate };
