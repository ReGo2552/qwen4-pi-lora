'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  const pieces=source.trim().split(/\s+/);
  const target=Number(setting);
  if(pieces.some(x=>!(/^[1-9]\d*$/).test(x))||!Number.isInteger(target)||target<0||target>500)return 'invalid';
  const sizes=pieces.map(Number),best=Array(target+1).fill(Infinity);
  best[0]=0;
  for(let k=1;k<=target;k++)for(const p of sizes)if(p<k)best[k]=Math.min(best[k],1+best[k-p]);
  return Number.isFinite(best[target])?String(best[target]):'impossible';
}

if (typeof module !== 'undefined') module.exports = { calculate };
