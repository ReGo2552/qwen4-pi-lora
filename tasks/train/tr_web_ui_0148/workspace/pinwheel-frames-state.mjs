export function initial() {
  return {frames:[]};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'frame': {
      if(v&&s.frames.length<6)s.frames.push(v);
      break;
    }
    case 'repeat': {
      const k=Number(v);if(s.frames.length&&s.frames.length<6)s.frames.push(...Array(k).fill(s.frames.at(-1)));
      break;
    }
    case 'squash': {
      s.frames=s.frames.filter((x,i,a)=>i===0||x!==a[i-1]);
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    film:s.frames.join('|')||'-',
    left:6-s.frames.length
  };
}
