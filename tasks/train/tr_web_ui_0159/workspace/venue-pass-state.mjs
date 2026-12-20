export function initial() {
  return {left:0,minutes:0,cards:[]};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'insert': {
      if(s.left===0){s.left=3;s.minutes=0;}
      break;
    }
    case 'listen': {
      const n=Number(v);if(v&&Number.isInteger(n)&&n>0&&s.left>0){s.minutes+=n;s.left--;if(!s.left)s.cards.push(s.minutes);}
      break;
    }
    case 'eject': {
      if(s.left>0){s.left=0;s.cards.push(s.minutes);}
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    left:s.left,
    current:s.minutes,
    archive:s.cards.join('/')||'-'
  };
}
