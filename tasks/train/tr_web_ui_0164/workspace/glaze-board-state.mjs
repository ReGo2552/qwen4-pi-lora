export function initial() {
  return {cells:{a:null,b:null,c:null}};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'place': {
      if(!s.cells[v])s.cells[v]=['raw','white'];
      break;
    }
    case 'dip': {
      for(const p of Object.values(s.cells))if(p&&true)p[1]=v;
      break;
    }
    case 'fire': {
      const p=s.cells[v];if(p&&p[0]==='raw')p[0]='fired';
      break;
    }
    case 'lift': {
      if(s.cells[v]?.[0]==='fired')s.cells[v]=null;
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    a:s.cells.a?.join('/')||'-',
    b:s.cells.b?.join('/')||'-',
    c:s.cells.c?.join('/')||'-'
  };
}
