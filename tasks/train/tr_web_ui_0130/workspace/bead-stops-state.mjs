export function initial() {
  return {pos:5,stops:[]};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'stop': {
      const p=Number(v);if(Number.isInteger(p)&&p>0&&p<10&&p!==s.pos&&!s.stops.includes(p))s.stops.push(p);
      break;
    }
    case 'run': {
      if(v==='left')s.pos=Math.max(0,...s.stops.filter(x=>x<=s.pos));else s.pos=Math.min(10,...s.stops.filter(x=>x>s.pos));
      break;
    }
    case 'lift': {
      s.stops=s.stops.filter(k=>k!==Number(v));
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    pos:s.pos,
    stops:[...s.stops].sort((a,b)=>a-b).join('/')||'-'
  };
}
