export function initial() {
  return {tile:'x', marks:{x:[],y:[],z:[]}};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'pick': {
      s.tile=v;
      break;
    }
    case 'trace': {
      const a=s.marks[s.tile];if(a.includes(v))s.marks[s.tile]=a.filter(x=>x!==v);else a.push(v);
      break;
    }
    case 'spin': {
      s.marks[s.tile]=s.marks[s.tile].map(k=>'NESW'[('NESW'.indexOf(k)+3)%4]);
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    tile:s.tile,
    edges:'NESW'.split('').filter(k=>s.marks[s.tile].includes(k)).join('')||'-',
    total:Object.values(s.marks).reduce((a,p)=>a+p.length,0)
  };
}
