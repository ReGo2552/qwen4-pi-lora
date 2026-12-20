export function initial() {
  return {stack:['red','blue','gold','ash'], hand:''};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'lift': {
      const i=s.stack.indexOf(v); if(!s.hand&&i>=0) s.hand=s.stack.splice(i,1)[0];
      break;
    }
    case 'tuck': {
      const i=s.stack.indexOf(v);
      if(s.hand&&i>=0) { s.stack.splice(i,0,s.hand); s.hand=''; }
      break;
    }
    case 'flip': {
      s.stack.reverse();
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    stack:s.stack.join('/'),
    hand:s.hand||'-'
  };
}
