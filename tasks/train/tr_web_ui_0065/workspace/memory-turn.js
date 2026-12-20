'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  const faces='ABACBC',done=new Set();let open=[];
  for(const [op,v] of source){
   if(op==='dismiss'){open=[];continue;}
   if(!/^[1-6]$/.test(v))continue;
   const n=+v;if(done.has(n)||open.includes(n)||open.length===2)continue;
   open.push(n);
   if(open.length===2&&faces[open[0]-1]===faces[n-1]){open.forEach(j=>done.add(j));open=[];}
  }
  return ([...done].sort().join(',')||'-')+' / '+(open.join(',')||'-');
}

if (typeof module !== 'undefined') module.exports = { calculate };
