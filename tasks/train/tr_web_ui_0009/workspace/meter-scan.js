'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  const pattern=source.replace(/\s+/g,''), foot=setting.replace(/\s+/g,'');
  if(!/^[Su]+$/.test(pattern)||!/^[Su]+$/.test(foot))return '—';
  for(let i=0;i<pattern.length;i++) {
   const need=foot[Math.min(i,foot.length-1)];
   if(pattern[i]!==need)return (i+1)+':'+need;
  }
  return 'match';
}

if (typeof module !== 'undefined') module.exports = { calculate };
