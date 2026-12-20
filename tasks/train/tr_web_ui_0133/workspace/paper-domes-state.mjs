export function initial() {
  return {r:[0,0,0,0],pins:[]};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'pin': {
      if(s.pins.includes(v))s.pins=s.pins.filter(k=>k!==v);else s.pins.push(v);
      break;
    }
    case 'tension': {
      for(const d of [-1,0,1]){const i=('ABCD'.indexOf(v)+4+d)%4;if(!s.pins.includes('ABCD'[i]))s.r[i]++;}
      break;
    }
    case 'level': {
      const free=s.r.filter((_,i)=>!s.pins.includes('ABCD'[i]));if(free.length){const m=Math.min(...s.r);s.r=s.r.map((x,i)=>s.pins.includes('ABCD'[i])?x:m);}
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    levels:s.r.join('/'),
    pins:[...'ABCD'].filter(k=>s.pins.includes(k)).join('')||'-'
  };
}
