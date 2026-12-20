'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  const base=Array.from(setting.trim()),out=new Set();
  for(const term of source.trim().split(/\s+/)){
   const x=Array.from(term);if(!term||x.length!==base.length)continue;
   const distance=x.reduce((s,c,i)=>s+Number(c!==base[i]),0);
   if(distance<=1)out.add(term);
  }
  return [...out].join(' / ')||'none';
}

if (typeof module !== 'undefined') module.exports = { calculate };
