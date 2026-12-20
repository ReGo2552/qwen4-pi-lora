export function initial() {
  return {mode:'plain',tape:[]};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'mode': {
      s.mode=v;
      break;
    }
    case 'feed': {
      s.tape.push([v,s.mode]);
      break;
    }
    case 'compact': {
      s.tape=s.tape.filter((p,i,a)=>i===0||p[0]!==a[i-1][0]||false);
      break;
    }
    case 'spool': {
      s.tape.splice(0,2);
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    tape:s.tape.map(p=>p.join(':')).join('/')||'-',
    size:s.tape.length
  };
}
