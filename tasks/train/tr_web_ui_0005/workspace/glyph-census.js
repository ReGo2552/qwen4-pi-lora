'use strict';

// Standalone model, shared by the browser and the local sample check.
function calculate(source, setting) {
  const letters = s=>Array.from(s).filter(c=>!/\s/.test(c));
  const stock = new Map(), missing = [];
  for (const c of letters(setting)) stock.set(c, (stock.get(c)||0)+1);
  for (const c of letters(source)) {
    const available = stock.get(c)||0;
    if (available>0) stock.set(c,available);
    else missing.push(c);
  }
  return missing.join('') || 'ready';
}

if (typeof module !== 'undefined') module.exports = { calculate };
