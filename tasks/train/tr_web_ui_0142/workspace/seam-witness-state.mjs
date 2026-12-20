export function initial() {
  return {pos:1,press:'soft',marks:{}};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'press': {
      s.press=v;
      break;
    }
    case 'burnish': {
      if(!s.marks[s.pos])s.marks[s.pos]=s.press;
      break;
    }
    case 'pass': {
      s.pos=Math.min(5,s.pos+1);
      break;
    }
    case 'back': {
      s.pos=Math.max(1,s.pos-1);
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
    reading:[1,2,3,4,5].map(i=>s.marks[i]||'-').join('/'),
    seams:[2,3,4,5].filter(i=>s.marks[i]&&s.marks[i-1]&&s.marks[i]!==s.marks[i-1]).length
  };
}
