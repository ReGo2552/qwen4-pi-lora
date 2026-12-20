export function initial() {
  return {coats:{a:0,b:0},marks:{a:0,b:0}};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'coat': {
      s.coats[v]++;
      break;
    }
    case 'mark': {
      s.marks[v]=s.coats[v];
      break;
    }
    case 'swap': {
      [s.coats.a,s.coats.b]=[s.coats.b,s.coats.a]; [s.marks.a,s.marks.b]=[s.marks.b,s.marks.a];
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    a:s.coats.a-s.marks.a,
    b:s.coats.b-s.marks.b,
    surfaces:s.coats.a+'/'+s.coats.b
  };
}
