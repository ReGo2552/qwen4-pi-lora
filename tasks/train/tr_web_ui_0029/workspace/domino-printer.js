'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  if(!['any','across'].includes(setting))return 'invalid';
  let init=0;for(const x of source)init|=1<<x;
  const memo=new Map();
  function count(mask){
   if(mask===65535)return 1;
   if(memo.has(mask))return memo.get(mask);
   let i=0;while(mask&(1<<i))i++;
   let ways=0;
   if(i<15 && !(mask&(1<<(i+1))))ways+=count(mask|(3<<i));
   if(setting==='any' && i<12 && !(mask&(1<<(i+4))))ways+=count(mask|(17<<i));
   memo.set(mask,ways);return ways;
  }
  return String(count(init));
}

if (typeof module !== 'undefined') module.exports = { calculate };
