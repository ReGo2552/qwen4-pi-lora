export function initial() {
  return {case:{a:2,b:2,c:2},line:[],lock:0};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'pick': {
      if(s.case[v]>0){s.case[v]--;s.line.push(v);}
      break;
    }
    case 'lock': {
      s.lock=s.line.length;
      break;
    }
    case 'mend': {
      if(s.line.length>=s.lock && s.line.length){const k=s.line.pop();s.case[k]++;}
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    line:s.line.join('')||'-',
    drawers:['a','b','c'].map(k=>s.case[k]).join('/'),
    locked:s.lock
  };
}
