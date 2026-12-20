export function initial() {
  return {lo:11,hi:18,edge:'left',stub:[]};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'edge': {
      s.edge=v;
      break;
    }
    case 'tear': {
      for(let i=0;i<Number(v)&&s.lo<s.hi;i++)s.stub.push(s.edge==='left'?s.lo++:s.hi--);
      break;
    }
    case 'bundle': {
      s.stub=[];
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    left:Math.max(0,s.hi-s.lo+1),
    stub:s.stub.join(',')||'-'
  };
}
