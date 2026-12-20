export function initial() {
  return {voice:'alto', part:{alto:[],tenor:[]}, book:[]};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'switch': {
      s.voice=v;
      break;
    }
    case 'mark': {
      if(v&&!/[.\s]/.test(v))s.part[s.voice].push(v);
      break;
    }
    case 'rest': {
      if(s.part[s.voice].length){s.book.push([s.voice,s.part[s.voice]]);s.part[s.voice]=[];}
      break;
    }
    case 'reopen': {
      const last=s.book.at(-1); if(last&&s.part[last[0]].length===0){s.part[s.voice]=last[1];s.book.pop();}
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    voice:s.voice,
    current:s.part[s.voice].join('.')||'-',
    score:s.book.map(x=>x[0]+':'+x[1].join('.')).join(' ')||'-'
  };
}
