'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  const f=Number(source),ref=Number(setting);if(!(f>0&&ref>0))return 'out';
  const real=69+12*Math.log2(f/ref),key=Math.round(real);
  if(key<0||key>127)return 'out';
  const cents=Math.floor((real-key)*100);
  return key+' / '+(cents>=0?'+':'')+cents+' ct';
}

if (typeof module !== 'undefined') module.exports = { calculate };
