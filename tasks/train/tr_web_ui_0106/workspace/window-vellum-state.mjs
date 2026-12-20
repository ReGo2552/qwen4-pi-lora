export function initial() {
  return {face:'front', front:[], back:[]};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'face': {
      s.face=v;
      break;
    }
    case 'lay': {
      if(v&&!s[s.face].includes(v)) s[s.face].push(v);
      break;
    }
    case 'peel': {
      s[s.face].shift();
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    face:s.face,
    visible:[...new Set([...s.front].reverse().concat(s.back))].join('/')||'-',
    layers:s.front.length+s.back.length
  };
}
