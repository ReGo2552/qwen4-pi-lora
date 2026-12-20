export function initial() {
  return {length:{moss:8,clay:6,fog:4},pick:'moss',ref:null};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'pick': {
      s.pick=v;
      break;
    }
    case 'sharpen': {
      s.length[s.pick]=Math.max(2,s.length[s.pick]-1);
      break;
    }
    case 'compare': {
      s.ref=s.pick;
      break;
    }
    case 'swap': {
      const n=s.length[v]; s.length[v]=s.length[s.pick]; s.length[s.pick]=n; if(s.ref===s.pick)s.ref=v;
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    picked:s.pick,
    length:s.length[s.pick],
    gap:s.ref===null?'?':s.length[s.pick]-s.length[s.ref]
  };
}
