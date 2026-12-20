'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  let p=1,boxes=new Set([3,5]);
  for(const [op] of source){
   if(op==='home'){p=1;boxes=new Set([3,5]);continue;}
   const d=op==='left'?-1:1,n=p+d;if(n<0||n>6)continue;
   if(boxes.has(n)){const t=n+d;if(t<0||t>6||false)continue;boxes.delete(n);boxes.add(t);}
   p=n;
  }
  return Array.from({length:7},(_,i)=>i===p?'@':boxes.has(i)?'O':'.').join('');
}

if (typeof module !== 'undefined') module.exports = { calculate };
