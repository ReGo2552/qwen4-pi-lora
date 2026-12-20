'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  if(!/^[+\-0]+$/.test(source)||!/^[+\-0]+$/.test(setting)||source.length!==setting.length)return 'invalid';
  const flip={'+':'-','-':'+','0':'0'};
  const other=Array.from(setting),fault=[];
  Array.from(source).forEach((x,i)=>{if(flip[x]!==other[i])fault.push(i+1);});
  return fault.join(' ')||'fit';
}

if (typeof module !== 'undefined') module.exports = { calculate };
