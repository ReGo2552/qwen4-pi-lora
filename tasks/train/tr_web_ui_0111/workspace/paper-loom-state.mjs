export function initial() {
  return {slot:'u', lengths:{u:2,v:3,w:5}, rack:[]};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'mount': {
      s.slot=v;
      break;
    }
    case 'cut': {
      const k=Number(v); if(Number.isInteger(k)&&k>0&&k<=s.lengths[s.slot]){s.lengths[s.slot]-=k;s.rack.push([s.slot,k]);}
      break;
    }
    case 'return': {
      if(s.rack.length){const [source,amount]=s.rack.pop();s.lengths[s.slot] +=amount;}
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    rest:['u','v','w'].map(k=>s.lengths[k]).join('/'),
    rack:s.rack.map(p=>p.join(':')).join(' ')||'-',
    mounted:s.slot
  };
}
