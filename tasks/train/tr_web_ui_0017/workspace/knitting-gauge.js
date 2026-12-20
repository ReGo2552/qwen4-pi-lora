'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  const parse=s=>/^([1-9]\d*)\/([1-9]\d*)$/.exec(s.trim());
  const gauge=parse(source),target=parse(setting);
  if(!gauge||!target)return '—';
  const [st,cm]=gauge.slice(1).map(Number),[width,repeat]=target.slice(1).map(Number);
  return String(Math.round(st*width/(cm*repeat))*repeat)+' sts';
}

if (typeof module !== 'undefined') module.exports = { calculate };
