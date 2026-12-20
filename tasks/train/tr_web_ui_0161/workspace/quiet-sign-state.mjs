export function initial() {
  return {room:'hall',n:{hall:0,nook:0},cap:{hall:3,nook:2}};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'room': {
      s.room=v;
      break;
    }
    case 'limit': {
      const n=Number(v);if(v&&Number.isInteger(n)&&n>0){s.cap[s.room]=n;s.n[s.room]=Math.min(s.n[s.room],n);}
      break;
    }
    case 'enter': {
      if(s.n[s.room]<s.cap[s.room])s.n[s.room]++;
      break;
    }
    case 'exit': {
      s.n[s.room]=Math.max(0,s.n[s.room]-1);
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    room:s.room,
    occupancy:s.n[s.room]+'/'+s.cap[s.room],
    lamp:s.n[s.room]>=s.cap[s.room]?'full':'space'
  };
}
