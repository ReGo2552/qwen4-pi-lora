export function initial() {
  return {pair:'AV', offsets:{}};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'pair': {
      if(/^[A-Z]{2}$/.test(v)) s.pair=v;
      break;
    }
    case 'nudge': {
      const d=Number(v); if(v&&Number.isInteger(d)&&Math.abs(d)<=4) s.offsets[s.pair]=Math.max(-8,Math.min(8,(s.offsets[s.pair]||0)+d));
      break;
    }
    case 'mirror': {
      const other=[...s.pair].reverse().join('');
      if(other!==s.pair) s.offsets[other]=(s.offsets[s.pair]||0);
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    pair:s.pair,
    offset:s.offsets[s.pair]||0,
    marks:Object.keys(s.offsets).filter(k=>s.offsets[k]).sort().map(k=>k+':'+s.offsets[k]).join(' ')||'-'
  };
}
