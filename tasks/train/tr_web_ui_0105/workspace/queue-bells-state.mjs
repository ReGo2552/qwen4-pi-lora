export function initial() {
  return {pending:[], last:'', tape:[]};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'ring': {
      if(v!==s.last){s.pending.push(v);s.last=v;}
      break;
    }
    case 'shot': {
      if(s.pending.length){s.tape.push(s.pending.shift()); s.last='';}
      break;
    }
    case 'silence': {
      s.last='';
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    waiting:s.pending.join('')||'-',
    tape:s.tape.join('')||'-',
    last:s.last||'-'
  };
}
