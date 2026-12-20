export function initial() {
  return {path:[],back:false};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'seen': {
      if(s.path.at(-1)!==v)s.path.push(v);
      break;
    }
    case 'cross': {
      const i=s.path.indexOf(v);if(i>=0){s.path.splice(i,1);s.path=s.path.filter((x,j,a)=>j===0||x!==a[j-1]);}
      break;
    }
    case 'reverse': {
      s.back=!s.back;
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    route:(s.back?[...s.path].reverse():s.path).join('>')||'-',
    direction:s.back?'back':'forth'
  };
}
