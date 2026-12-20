export function initial() {
  return {alt:0,marks:{}};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'step': {
      s.alt+=v==='up'?1:-1;
      break;
    }
    case 'peak': {
      if(v)s.marks[v]=Math.max(s.marks[v]??s.alt,s.alt);
      break;
    }
    case 'erase': {
      delete s.marks[v];
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    height:s.alt,
    horizon:Math.max(0,...Object.values(s.marks)),
    names:Object.keys(s.marks).sort().join(',')||'-'
  };
}
