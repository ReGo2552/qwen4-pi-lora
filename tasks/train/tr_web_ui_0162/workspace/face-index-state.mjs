export function initial() {
  return {p:1,marks:[]};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'go': {
      const p=Number(v);if(v&&Number.isInteger(p)&&p>=1&&p<=40)s.p=p;
      break;
    }
    case 'mark': {
      if(!s.marks.includes(s.p))s.marks.push(s.p);
      break;
    }
    case 'rub': {
      s.marks=s.marks.filter(p=>p!==s.p);
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    page:s.p,
    leaf:Math.ceil(s.p/2)+(s.p%2?'r':'v'),
    marks:s.marks.map(p=>Math.ceil(p/2)+(p%2?'r':'v')).join('/')||'-'
  };
}
