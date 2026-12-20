export function initial() {
  return {pending:{lime:2,rust:1,blue:3},open:{lime:0,rust:0,blue:0},sealed:[]};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'allocate': {
      if(s.pending[v]){s.pending[v]--;s.open[v]++;}
      break;
    }
    case 'seal': {
      if(Object.values(s.open).some(Boolean)){s.sealed.push(Object.values(s.open).join('/'));for(const k in s.open)s.open[k]=0;}
      break;
    }
    case 'unpack': {
      for(const k in s.open){s.pending[k]=s.open[k];s.open[k]=0;}
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    stock:Object.values(s.pending).join('/'),
    current:Object.values(s.open).join('/'),
    seals:s.sealed.join(' ')||'-'
  };
}
