export function initial() {
  return {visits:{N:0,S:0,W:0},rounds:0};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'pass': {
      s.visits[v]++;
      break;
    }
    case 'round': {
      if(Object.values(s.visits).every(x=>x>0)){s.rounds++;for(const k of Object.keys(s.visits))s.visits[k]=0;}
      break;
    }
    case 'forget': {
      s.visits[v]=0;
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    visits:['N','S','W'].map(k=>s.visits[k]).join('/'),
    rounds:s.rounds
  };
}
