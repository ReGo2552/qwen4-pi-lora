export function initial() {
  return {mat:[], pins:[]};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'pull': {
      const id=[v+'1',v+'2'].find(k=>!s.mat.includes(k)); if(id)s.mat.push(id);
      break;
    }
    case 'pin': {
      if(s.mat.includes(v)&&!s.pins.includes(v))s.pins.push(v);
      break;
    }
    case 'sweep': {
      s.mat=s.mat.filter(k=>!s.pins.includes(k));
      break;
    }
    case 'release': {
      s.pins=s.pins.filter(k=>k!==v);
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    mat:s.mat.join(',')||'-',
    pins:s.pins.join(',')||'-'
  };
}
