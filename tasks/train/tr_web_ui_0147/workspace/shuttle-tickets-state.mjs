export function initial() {
  return {entry:'',tokens:0};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'board': {
      if(!s.entry)s.entry=v;
      break;
    }
    case 'alight': {
      if(s.entry){const a='OP'.includes(s.entry),b='OP'.includes(v);s.tokens+=s.entry===v?0:a&&!b?2:1;s.entry='';}
      break;
    }
    case 'cancel': {
      s.entry='';
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    on:s.entry||'-',
    tokens:s.tokens
  };
}
