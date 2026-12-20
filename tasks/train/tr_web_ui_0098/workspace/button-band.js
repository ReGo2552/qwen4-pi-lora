'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  const n=Number(source),k=Number(setting);
  if(!source||!setting||![n,k].every(x=>Number.isInteger(x)&&x>=0&&x<=60))return 'invalid';
  const top=n-k;if(k===0)return '1';if(top<k)return '0';
  let result=1n;
  for(let i=1;i<=k;i++)result=result*BigInt(top-i+1)/BigInt(i);
  return String(result);
}

if (typeof module !== 'undefined') module.exports = { calculate };
