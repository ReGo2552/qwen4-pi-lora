'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  const raw=source.trim().split(/\s+/), notes=raw.map(Number), t=Number(setting);
  if (!source.trim() || !Number.isInteger(t) || t<0 || raw.some((s,i)=>!/^\d+$/.test(s)||notes[i]>127)) return '—';
  const out=[];
  for(let i=1;i<notes.length;i++) {
   const d=notes[i]-notes[i-1];
   out.push(d>=t?'↑':d< -t?'↓':'=');
  }
  return out.join('')||'start';
}

if (typeof module !== 'undefined') module.exports = { calculate };
