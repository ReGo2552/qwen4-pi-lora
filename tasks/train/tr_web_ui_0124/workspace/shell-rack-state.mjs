export function initial() {
  return {mode:'ink',runs:[]};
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
    case 'stamp': {
      if(v)s.runs.push([v,s.mode]);
      break;
    }
    case 'reprint': {
      const old=s.runs.find(r=>r[0]===v);if(old)s.runs.push([...old]);
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    mode:s.mode,
    roll:s.runs.map(r=>r.join(':')).join('/')||'-',
    counts:['ink','rub'].map(k=>s.runs.filter(r=>r[1]===k).length).join('/')
  };
}
