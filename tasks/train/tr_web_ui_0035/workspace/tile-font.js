'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  if(!['msb','lsb'].includes(setting))return 'invalid';
  const rows=[0,0,0,0];
  for(const i of source){const column=i%4;rows[i>>2]|=1<<(setting==='msb'?column:3-column);}
  return rows.map(n=>n.toString(16).toUpperCase()).join('');
}

if (typeof module !== 'undefined') module.exports = { calculate };
