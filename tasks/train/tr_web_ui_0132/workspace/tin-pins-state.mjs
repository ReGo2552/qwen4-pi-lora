export function initial() {
  return {side:'left',left:'',right:'',tray:[]};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'side': {
      s.side=v;
      break;
    }
    case 'load': {
      if(v)s[s.side]=v;
      break;
    }
    case 'strike': {
      if(s.left&&s.right&&true){s.tray.push(s.left+'/'+s.right);s.left=s.right='';}
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    pins:(s.left||'-')+'/'+(s.right||'-'),
    tray:s.tray.join(' ')||'-'
  };
}
