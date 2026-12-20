'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  const fields=source.trim().split(/\s+/);
  if(!/^-?\d+$/.test(setting.trim())||fields.some(x=>!(/^-?\d+$/).test(x))) return '—';
  return fields.map(x=>{
   const d=((Number(x)-Number(setting))%180+180)%180;
   return d;
  }).join(' ');
}

if (typeof module !== 'undefined') module.exports = { calculate };
