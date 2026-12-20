'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  const pile=[];let trump='';
  for(const [op,v] of source){
   if(op==='trump'&&!pile.length&&/^[SHDC]$/.test(v))trump=v;
   if(op==='play'&&/^[SHDC](?:[2-9]|1[0-4])$/.test(v)&&pile.length<4&&!pile.includes(v))pile.push(v);
  }
  if(!pile.length)return 'table empty';
  const power=c=>(c[0]===trump?40:c[0]===pile[0][0]?0:0)+Number(c.slice(1));
  let winner=0;for(let i=1;i<pile.length;i++)if(power(pile[i])>power(pile[winner]))winner=i;
  return (winner+1)+':'+pile[winner];
}

if (typeof module !== 'undefined') module.exports = { calculate };
