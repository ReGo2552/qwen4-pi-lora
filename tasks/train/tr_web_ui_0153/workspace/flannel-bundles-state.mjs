export function initial() {
  return {width:3,loose:0,packed:0};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'add': {
      const n=Number(v);if(v&&Number.isInteger(n)&&n>=1&&n<=30)s.loose+=n;
      break;
    }
    case 'pack': {
      const k=Math.floor(s.loose/s.width);s.packed+=k;s.loose%=s.width;
      break;
    }
    case 'resize': {
      s.width=Number(v); s.packed=0;
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    width:s.width,
    loose:s.loose,
    packed:s.packed
  };
}
