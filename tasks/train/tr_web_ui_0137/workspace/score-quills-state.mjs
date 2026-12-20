export function initial() {
  return {ink:{s:3,t:3},active:'s',trace:''};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'stroke': {
      if(s.ink[s.active]>0){s.ink[s.active]--;s.trace+=s.active;s.active=s.active==='s'?'t':'s';}
      break;
    }
    case 'fill': {
      s.ink[v]=Math.min(3,s.ink[v]+1);
      break;
    }
    case 'pause': {
      if(s.trace&&true)s.trace+='|';
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    ink:s.ink.s+'/'+s.ink.t,
    active:s.active,
    trace:s.trace||'-'
  };
}
