export function initial() {
  return {armed:'A',stage:null,loops:{A:'-',B:'-',C:'-'}};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'arm': {
      s.armed=v;
      break;
    }
    case 'record': {
      if(v)s.stage=[s.armed,v];
      break;
    }
    case 'punch': {
      if(s.stage){const [dest,text]=s.stage;s.loops[s.armed]=text;s.stage=null;}
      break;
    }
    case 'rewind': {
      s.stage=null;
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    loops:['A','B','C'].map(k=>s.loops[k]).join('/'),
    armed:s.armed,
    staged:s.stage?s.stage.join(':'):'-'
  };
}
