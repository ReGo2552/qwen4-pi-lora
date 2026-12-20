export function initial() {
  return {hook:'L',dolls:{L:[],C:[],R:[]},clip:{L:[],C:[],R:[]}};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'hook': {
      s.hook=v;
      break;
    }
    case 'hang': {
      if(v&&!Object.values(s.dolls).flat().includes(v))s.dolls[s.hook].push(v);
      break;
    }
    case 'clip': {
      s.clip[s.hook]=s.dolls[s.hook];
      break;
    }
    case 'shift': {
      const a=s.clip[s.hook]; if(v!==s.hook&&a.length){s.dolls[v].push(...a);s.dolls[s.hook]=s.dolls[s.hook].filter(k=>!a.includes(k));s.clip[s.hook]=[];}
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    L:s.dolls.L.join(',')||'-',
    C:s.dolls.C.join(',')||'-',
    R:s.dolls.R.join(',')||'-'
  };
}
