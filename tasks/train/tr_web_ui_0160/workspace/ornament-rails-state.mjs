export function initial() {
  return {brush:'red',row:['.','.','.','.']};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'brush': {
      s.brush=v;
      break;
    }
    case 'bead': {
      s.row[Number(v)-1]=s.brush;
      break;
    }
    case 'mirror': {
      s.row[3]=s.row[0];if(s.row[1]!=='.')s.row[2]=s.row[1];
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    rail:s.row.join(' '),
    brush:s.brush
  };
}
