'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  const col = Number(setting);
  if (!Number.isInteger(col) || col < 1) return '—';
  return source.split(/\r?\n/).filter(s=>s.trim()).map(line=>{
    const c = line[col-1];
    return c === ' ' ? '·' : (c ?? '_');
  }).join('') || '—';
}

if (typeof module !== 'undefined') module.exports = { calculate };
