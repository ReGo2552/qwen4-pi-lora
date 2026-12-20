export function initial() {
  return {mask:0};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'set': {
      s.mask|=1<<Number(v);
      break;
    }
    case 'invert': {
      s.mask=(~s.mask)&31;
      break;
    }
    case 'shift': {
      if(v==='left')s.mask=s.mask>>1;else s.mask=(((s.mask<<1)|(s.mask>>4))&31);
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    lamps:Array.from({length:5},(_,i)=>(s.mask>>i)&1).join(''),
    lit:s.mask.toString(2).replaceAll('0','').length
  };
}
