export function initial() {
  return {parts:[], pending:''};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'word': {
      if(v){const pad=s.parts.length?(s.pending==='thin'?'.':s.pending==='wide'?'..':''):'';s.parts.push(pad+v);s.pending='';}
      break;
    }
    case 'space': {
      s.pending=v;
      break;
    }
    case 'back': {
      s.parts.pop();s.pending='';
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    proof:s.parts.join('')||'-',
    pending:s.pending||'-',
    words:s.parts.length
  };
}
