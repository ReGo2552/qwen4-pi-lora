'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  const row=Number(setting);if(!Number.isInteger(row)||row<1||row>4)return 'invalid';
  let x=0,y=row-1,north=false,hits=0;const on=new Set(source);
  while(x<4&&y>=0){
   if(on.has(4*y+x)){north=true;hits++;}
   if(north)y--;else x++;
  }
  return (north?'N'+(x+1):'E'+(y+1))+':'+hits;
}

if (typeof module !== 'undefined') module.exports = { calculate };
