export function initial() {
  return {x:0,points:{},pair:'AB'};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'drift': {
      const n=Number(v); if(Number.isInteger(n)&&Math.abs(n)<=3)s.x+=n;
      break;
    }
    case 'capture': {
      if(!(v in s.points))s.points[v]=s.x;
      break;
    }
    case 'between': {
      s.pair=v;
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    x:s.x,
    link:s.pair,
    span:s.pair[0] in s.points&&s.pair[1] in s.points?s.points[s.pair[1]]-s.points[s.pair[0]]:'?'
  };
}
