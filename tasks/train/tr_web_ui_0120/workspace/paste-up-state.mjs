export function initial() {
  return {at:0,frames:{}};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'position': {
      s.at=Number(v);
      break;
    }
    case 'dab': {
      if(v&&v!=='@')s.frames[s.at]=v;
      break;
    }
    case 'freeze': {
      if(!(s.at in s.frames))s.frames[s.at]=Object.values(s.frames).at(-1)||'@';
      break;
    }
    case 'clear': {
      delete s.frames[s.at];
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    frame:s.at,
    output:s.frames[s.at]==='@'?Object.entries(s.frames).filter(([i,t])=>+i<s.at&&t!=='@').sort((a,b)=>+b[0]-+a[0])[0]?.[1]||'blank':s.frames[s.at]||'blank',
    holds:Object.values(s.frames).filter(k=>k==='@').length
  };
}
