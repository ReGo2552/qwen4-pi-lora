export function initial() {
  return {left:'',right:'',links:[]};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'left': {
      if(v)s.left=v;
      break;
    }
    case 'right': {
      if(v)s.right=v;
      break;
    }
    case 'stitch': {
      if(s.left&&s.right&&true){s.links.push([s.left,s.right]);s.left=s.right='';}
      break;
    }
    case 'unstitch': {
      s.links.pop();
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    hands:(s.left||'-')+'/'+(s.right||'-'),
    links:s.links.map(p=>p.join('>')).join(' ')||'-'
  };
}
