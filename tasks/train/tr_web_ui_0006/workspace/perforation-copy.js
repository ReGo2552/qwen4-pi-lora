'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  if(source.length!==setting.length||/[^.x]/.test(source+setting))return 'invalid';
  return Array.from(source,(c,i)=>c===setting[i]?'.':c==='x'?'-':'+').join('') || 'blank';
}

if (typeof module !== 'undefined') module.exports = { calculate };
