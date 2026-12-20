'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  const n=Number(source),rate=Number(setting);
  if(!source||!setting||!Number.isSafeInteger(n)||n<0||!Number.isInteger(rate)||rate<1||rate>60)return 'invalid';
  const sec=Math.floor(n/rate),mins=Math.floor(sec/60);
  return [Math.floor(mins/60),mins,sec%60,n%rate].map(a=>String(a).padStart(2,'0')).join(':');
}

if (typeof module !== 'undefined') module.exports = { calculate };
