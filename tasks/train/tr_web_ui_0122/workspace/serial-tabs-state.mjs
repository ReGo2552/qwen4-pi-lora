export function initial() {
  return {serial:{indigo:1,amber:1,rose:1},roll:[]};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'issue': {
      s.roll.push(v+'/'+s.serial[v]++);
      break;
    }
    case 'retract': {
      if(s.roll.length){const t=s.roll.pop(); const color=t.split('/')[0];s.serial[color]--;}
      break;
    }
    case 'tear': {
      s.roll=[];
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    roll:s.roll.join(' ')||'-',
    next:Object.values(s.serial).join('/')
  };
}
