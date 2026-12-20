'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  const top=Number(source),den=Number(setting);if(!source||!setting||!Number.isInteger(top)||!Number.isInteger(den)||Math.abs(top)>1e6||den<1||den>1e6)return 'invalid';
  const n=Math.abs(top),whole=Math.floor(n/den),rem=n%den,sign=top<0?'-':'';
  if(!rem)return sign+whole;
  let a=rem,b=den;while(b){[a,b]=[b,a%b];}
  return sign+(whole+' ')+(rem/a)+'/'+(den/a);
}

if (typeof module !== 'undefined') module.exports = { calculate };
