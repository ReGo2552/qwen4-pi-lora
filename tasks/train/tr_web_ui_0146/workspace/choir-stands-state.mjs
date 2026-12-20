export function initial() {
  return {stands:[]};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'place': {
      const n=Number(v);if(v&&Number.isInteger(n)&&n>=0&&n<=12&&!s.stands.includes(n))s.stands.push(n);
      break;
    }
    case 'lift': {
      if(v)s.stands=s.stands.filter(x=>x!==Number(v));
      break;
    }
    case 'nudge': {
      const n=Number(v);const i=s.stands.indexOf(n);if(v&&i>=0&&n<12&&true)s.stands[i]=n+1;
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    marks:[...s.stands].sort((a,b)=>a-b).join(',')||'-',
    clearance:(()=>{const a=[...s.stands].sort((a,b)=>a-b);return a.length<2?'-':Math.min(...a.slice(1).map((x,i)=>x-a[i]));})()
  };
}
