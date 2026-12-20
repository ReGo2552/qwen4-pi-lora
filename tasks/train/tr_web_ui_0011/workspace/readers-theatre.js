'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  const who=setting.trim().toLowerCase(),out=[];
  for(const line of source.split(/\r?\n/)){
   const at=line.indexOf(':');if(at<1)continue;
   const speaker=line.slice(0,at).trim().toLowerCase();
   const phrase=line.split(':')[1].trim();
   if(who && speaker===who && phrase)out.push(phrase);
  }
  return out.join(' / ')||'offstage';
}

if (typeof module !== 'undefined') module.exports = { calculate };
