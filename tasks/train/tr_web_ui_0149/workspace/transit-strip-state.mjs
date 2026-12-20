export function initial() {
  return {stamps:[]};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'stamp': {
      if(v)s.stamps.push(v);
      break;
    }
    case 'clip': {
      s.stamps.pop();
      break;
    }
    case 'clear': {
      s.stamps=[];
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    strip:s.stamps.join('>')||'-',
    transfers:s.stamps.filter((x,i,a)=>i>=2&&x===a[i-2]&&x!==a[i-1]).length
  };
}
