export function initial() {
  return {pos:1,ink:{}};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'slot': {
      s.pos=Number(v);
      break;
    }
    case 'pencil': {
      if(v)s.ink[s.pos]=v;
      break;
    }
    case 'turn': {
      const step=v==='next'?2:-2; const next=s.pos+step; s.pos=Math.max(1,Math.min(8,next));
      break;
    }
    case 'blot': {
      const right=Math.ceil(s.pos/2)*2; delete s.ink[right];delete s.ink[right-1];
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    slot:s.pos,
    spread:[1,2].map(n=>s.ink[(Math.ceil(s.pos/2)-1)*2+n]||'—').join('/'),
    count:Object.keys(s.ink).length
  };
}
