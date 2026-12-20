'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  const n=Number(source), k=Number(setting);
  if(!Number.isInteger(n)||!Number.isInteger(k)||n<1||n>32||k<0||k>n) return '—';
  return Array.from({length:n},(_,i)=>(i*k)%n<=k?'x':'.').join('');
}

if (typeof module !== 'undefined') module.exports = { calculate };
