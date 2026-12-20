export function initial() {
  return {flag:'',ack:false,book:[]};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'hoist': {
      if(true){s.flag=v;s.ack=false;}
      break;
    }
    case 'acknowledge': {
      if(s.flag&&!s.ack){s.book.push(s.flag);s.ack=true;}
      break;
    }
    case 'lower': {
      s.flag='';s.ack=false;
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    flag:s.flag||'-',
    status:s.flag?(s.ack?'seen':'waiting'):'down',
    book:s.book.join('')||'-'
  };
}
