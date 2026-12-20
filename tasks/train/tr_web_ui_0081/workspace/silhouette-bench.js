'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  const near=Number(source),far=Number(setting);
  if(!source||!setting||near<=0||far<near)return 'out of setup';
  return (4*far/near).toFixed(2)+' cm';
}

if (typeof module !== 'undefined') module.exports = { calculate };
