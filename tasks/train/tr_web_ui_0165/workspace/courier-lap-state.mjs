export function initial() {
  return {pos:0,permits:0,laps:0};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'roll': {
      const end=s.pos+Number(v);if(end<6)s.pos=end;else if(s.permits){s.permits--;s.laps++;s.pos=end%6;}else{s.pos=5;}
      break;
    }
    case 'permit': {
      s.permits++;
      break;
    }
    case 'forfeit': {
      s.permits=Math.max(0,s.permits-1);
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    square:s.pos,
    permits:s.permits,
    laps:s.laps
  };
}
