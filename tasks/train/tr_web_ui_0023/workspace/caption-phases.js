'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  const a=Array.from(source).length,b=Array.from(setting).length;
  if(!a||!b)return '—';
  let x=a,y=b;
  while(y){const r=x%y;x=y;y=r;}
  return (a*b)+' ticks';
}

if (typeof module !== 'undefined') module.exports = { calculate };
