export function initial() {
  return {front:36,pos:0,next:null};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'spindle': {
      s.front=Number(v);
      break;
    }
    case 'predict': {
      const d=v==='easier'?1:-1; s.next=Math.max(0,Math.min(4,(s.next??s.pos)+d));
      break;
    }
    case 'accept': {
      if(s.next!==null){s.pos=s.next;s.next=null;}
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    gear:[12,15,19,24,30][s.pos],
    preview:s.next===null?'-':[12,15,19,24,30][s.next],
    ratio:(s.front/[12,15,19,24,30][s.pos]).toFixed(2)
  };
}
