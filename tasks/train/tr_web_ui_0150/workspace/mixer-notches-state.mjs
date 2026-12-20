export function initial() {
  return {fixed:0,draft:0};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'drag': {
      const n=Number(v);if(v&&Number.isFinite(n))s.draft=Math.max(0,Math.min(10,n));
      break;
    }
    case 'release': {
      let best=0;for(const x of [3,7,10])if(Math.abs(x-s.draft)<Math.abs(best-s.draft))best=x;s.fixed=s.draft=best;
      break;
    }
    case 'abort': {
      s.draft=s.fixed;
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    fixed:s.fixed,
    draft:s.draft
  };
}
