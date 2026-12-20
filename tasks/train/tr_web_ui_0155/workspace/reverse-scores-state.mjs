export function initial() {
  return {part:'cantus',cantus:[],bass:[]};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'part': {
      s.part=v;
      break;
    }
    case 'sing': {
      s[s.part].push(v);
      break;
    }
    case 'knife': {
      s[s.part].pop();
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    score:s.cantus.join('')+'/'+s.bass.join(''),
    answer:(()=>{for(let k=Math.min(s.cantus.length,s.bass.length);k>0;k--)if(s.cantus.slice(-k).join('')===s.bass.slice(0,k).join(''))return k;return 0;})(),
    line:s.part
  };
}
