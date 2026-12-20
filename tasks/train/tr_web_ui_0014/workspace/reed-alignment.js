'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  const parts=s=>s.trim()?s.trim().split(/\s+/):[];
  const keys=parts(source), shifts=parts(setting);
  if([...keys,...shifts].some(x=>!/^[-+]?\d+$/.test(x))||keys.some(x=>Number(x)<0||Number(x)>127))return '—';
  const sounding=new Set();
  for(const k of keys)for(const d of shifts){const n=Number(k)+Number(d);if(n>=0 && n<=127)sounding.add(n);}
  return [...sounding].sort().join(',')||'silent';
}

if (typeof module !== 'undefined') module.exports = { calculate };
