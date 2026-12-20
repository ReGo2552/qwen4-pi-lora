'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  const a=Array.from(source), b=Array.from(setting);
  if(source===setting)return 'clean';
  if(a.length!==b.length)return 'different';
  const changed=a.flatMap((c,i)=>c!==b[i]?[i]:[]);
  if(changed.length!==2)return 'different';
  const [i,j]=changed;
  return j>i && a[i]===b[j] && a[j]===b[i] ? (i+1)+'↔'+(j+1) : 'different';
}

if (typeof module !== 'undefined') module.exports = { calculate };
