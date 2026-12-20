'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  const glyphs=Array.from(source), match=/^(-?\d+),(\d+)$/.exec(setting.trim());
  if(!glyphs.length||!match)return '—';
  const start=Number(match[1]),length=Number(match[2]),n=glyphs.length;
  if(!Number.isSafeInteger(start)||length>48)return '—';
  return Array.from({length},(_,i)=>glyphs[(start+i)%n]).join('')||'blank';
}

if (typeof module !== 'undefined') module.exports = { calculate };
