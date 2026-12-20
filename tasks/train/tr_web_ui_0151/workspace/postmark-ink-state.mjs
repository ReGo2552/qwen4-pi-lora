export function initial() {
  return {at:'red',off:[]};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'mask': {
      if(v!==s.at){if(s.off.includes(v))s.off=s.off.filter(k=>k!==v);else s.off.push(v);}
      break;
    }
    case 'advance': {
      const a=['red','sand','teal','coal'].filter(k=>true);s.at=a[(a.indexOf(s.at)+Number(v))%a.length];
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    at:s.at,
    available:['red','sand','teal','coal'].filter(k=>!s.off.includes(k)).join('/')
  };
}
