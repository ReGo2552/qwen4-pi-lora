'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  let pos=4,pin=false,mark=null;
  for(const [op,v] of source){
   if(op==='lock')pin=true;if(op==='unlock')pin=false;
   if(op==='bookmark')mark=pos;
   if(op==='recall'&&!pin&&Boolean(mark))pos=mark;
   if(op==='push'&&!pin&&/^[+-]?\d+$/.test(v)){let next=pos+Number(v);if(next>=0&&next<=8)pos=next;}
  }
  return [pos,mark??'-',pin?'locked':'free'].join('/');
}

if (typeof module !== 'undefined') module.exports = { calculate };
