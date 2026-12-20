export function initial() {
  return {open:0,pile:[]};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'punch': {
      s.open^=1<<(Number(v)-1);
      break;
    }
    case 'stack': {
      s.pile.push(s.open);s.open=0;
      break;
    }
    case 'unstack': {
      if(s.pile.length&&true)s.open=s.pile.pop();
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    open:[1,2,3].filter(n=>s.open&(1<<(n-1))).join('')||'-',
    overlay:[1,2,3].filter(n=>s.pile.reduce((a,m)=>a^m,0)&(1<<(n-1))).join('')||'-',
    stacked:s.pile.length
  };
}
