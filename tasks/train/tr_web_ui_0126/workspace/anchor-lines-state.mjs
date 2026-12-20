export function initial() {
  return {tail:[],pin:0};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'tie': {
      if(v&&s.tail.length<4)s.tail.push(v);
      break;
    }
    case 'mark': {
      s.pin=s.tail.length;
      break;
    }
    case 'trim': {
      if(s.tail.length>=s.pin)s.tail.pop();
      break;
    }
    case 'release': {
      s.pin=0;
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    tail:s.tail.join('>')||'-',
    pin:s.pin
  };
}
