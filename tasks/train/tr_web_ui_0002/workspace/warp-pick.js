'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  const read = raw => raw.trim() ? raw.trim().split(/\s+/) : [];
  const warp = read(source), raised = read(setting);
  if (!warp.length || [...warp, ...raised].some(k => !/^[1-8]$/.test(k))) return '—';
  const active = new Set(raised.slice(0, 1));
  return warp.map(k => active.has(k) ? '▲' : '·').join('');
}

if (typeof module !== 'undefined') module.exports = { calculate };
