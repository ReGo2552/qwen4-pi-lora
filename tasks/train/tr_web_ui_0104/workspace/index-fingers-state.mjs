export function initial() {
  return {open:[], trail:[]};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'spread': {
      if(!s.open.includes(v)){s.open.push(v); if(!s.trail.includes(v))s.trail.push(v);}
      break;
    }
    case 'fold': {
      s.open=s.open.filter(k=>k!==v);
      break;
    }
    case 'erase': {
      s.trail=[];
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    open:['sun','oak','bay'].filter(k=>s.open.includes(k)).join('/')||'-',
    trail:s.trail.join('>')||'-'
  };
}
