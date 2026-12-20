'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  const n=Number(source);
  const m=/^([1-9]\d*),(\d+)$/.exec(setting.trim());
  if(!Number.isInteger(n)||n<1||n>1000||!m)return 'invalid';
  const step=Number(m[1]), off=Number(m[2]), marks=[];
  for(let x=off||step;x<=n;x+=step)marks.push((marks.length%2?'M':'V')+x);
  return marks.join(' ')||'plain';
}

if (typeof module !== 'undefined') module.exports = { calculate };
