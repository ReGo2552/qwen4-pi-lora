'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  const mm=Number(source),v=Number(setting);
  if(!source||!setting||!Number.isSafeInteger(mm)||!Number.isInteger(v)||v<0||v>19)return 'invalid';
  const value=mm+(mm<0?-v:v)/20;
  return value.toFixed(2)+' mm';
}

if (typeof module !== 'undefined') module.exports = { calculate };
