export function initial() {
  return {dish:'A', pupil:'Lea', rev:{A:1,B:1,C:1}, notes:{Lea:{},Paz:{}}};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'dish': {
      s.dish=v;
      break;
    }
    case 'pupil': {
      s.pupil=v;
      break;
    }
    case 'teach': {
      s.notes[s.pupil][s.dish]=1;
      break;
    }
    case 'revise': {
      s.rev[s.dish]++;
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    pupil:s.pupil,
    card:['A','B','C'].filter(k=>k in s.notes[s.pupil]).map(k=>k+':'+(s.notes[s.pupil][k]===s.rev[k]?'current':'stale')).join(' ')||'-',
    version:s.rev[s.dish]
  };
}
