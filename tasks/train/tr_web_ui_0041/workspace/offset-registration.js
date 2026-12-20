'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  const m=/^(-?[0-3]),(-?[0-3])$/.exec(setting);if(!m)return 'invalid';
  const dx=+m[1],dy=+m[2],on=new Set(source);let both=0;
  for(const i of source){const x=i%4+dx,y=(i>>2)+dy;if(x>=-4&&x<8&&y>=0&&y<4&&on.has(4*y+x))both++;}
  return String(both);
}

if (typeof module !== 'undefined') module.exports = { calculate };
