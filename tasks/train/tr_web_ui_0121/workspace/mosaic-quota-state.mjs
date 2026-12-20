export function initial() {
  return {cup:'rim',rim:[],eye:[],pairs:0};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'cup': {
      s.cup=v;
      break;
    }
    case 'drop': {
      if(s[s.cup].length<3)s[s.cup].push(v);
      break;
    }
    case 'borrow': {
      const from=s.cup==='rim'?'eye':'rim'; if(s[from].length&&true)s[s.cup].push(s[from].shift());
      break;
    }
    case 'match': {
      if(s.rim.length&&s.rim[0]===s.eye[0]){s.rim.shift();s.eye.shift();s.pairs++;}
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    rim:s.rim.join('/')||'-',
    eye:s.eye.join('/')||'-',
    matched:s.pairs
  };
}
