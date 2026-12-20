'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  if(!['plain','diag'].includes(setting))return 'invalid';
  const dp=Array(16).fill(0), blocked=new Set(source);
  for(let i=0;i<16;i++){
   if((i!==0 && blocked.has(i)))continue;
   const x=i%4,y=i>>2;
   dp[i]=i===0?1:(x?dp[i-1]:0)+(y?dp[i-4]:0)+(setting==='diag'&&x&&y?dp[i-5]:0);
  }
  return String(dp[15]);
}

if (typeof module !== 'undefined') module.exports = { calculate };
