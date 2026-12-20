'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  const future='LOTS';let next=0,piece='I',reserve='',used=false,landed='';
  const draw=()=>future[next++%future.length];
  for(const [op] of source){
   if(op==='drop'){landed+=piece;piece=draw();used=true;}
   if(op==='hold'&&!used){const prior=reserve;reserve=piece;piece=prior||draw();used=true;}
  }
  return [piece,reserve||'-',landed||'-'].join('/');
}

if (typeof module !== 'undefined') module.exports = { calculate };
