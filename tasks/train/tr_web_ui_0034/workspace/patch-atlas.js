'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  if(!['ink','negative'].includes(setting))return 'invalid';
  const set=new Set(source);
  function block(x,y,s){
   if(s===1)return String(Number(set.has(y*4+x)!==(setting==='negative')));
   const h=s/2,parts=[block(x,y,h),block(x,y+h,h),block(x+h,y,h),block(x+h,y+h,h)];
   if(parts.every(v=>v===parts[0])&&parts[0].length===1)return parts[0];
   return '('+parts.join('')+')';
  }
  return block(0,0,4);
}

if (typeof module !== 'undefined') module.exports = { calculate };
