'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  const a=Number(source),b=Number(setting);
  if(!Number.isInteger(a)||!Number.isInteger(b)||a<=0||b<=0)return 'invalid';
  const free=a-b-25;
  return free>0?'idle '+free+' ms':'over '+(-free)+' ms';
}

if (typeof module !== 'undefined') module.exports = { calculate };
