export function initial() {
  return {up:12,down:0,rate:1,open:true,empty:0};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'rate': {
      s.rate=+v;
      break;
    }
    case 'tick': {
      const n=Number(v);if(v&&s.open&&Number.isInteger(n)&&n>=1&&n<=9&&s.up>0){const transfer=Math.min(s.up,n*s.rate);s.up-=transfer;s.down+=transfer;if(!s.up)s.empty++;}
      break;
    }
    case 'gate': {
      s.open=!s.open;
      break;
    }
    case 'flip': {
      s.up=12;s.down=0;
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    bulbs:s.up+'/'+s.down,
    empty:s.empty,
    gate:s.open?'open':'closed'
  };
}
