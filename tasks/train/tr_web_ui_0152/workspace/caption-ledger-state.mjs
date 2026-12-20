export function initial() {
  return {rows:[]};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'push': {
      const n=Number(v);if(v&&Number.isInteger(n)&&n>0&&n<=100)s.rows.push(n);
      break;
    }
    case 'fit': {
      const cap=Number(v);if(v&&Number.isInteger(cap)&&cap>0){let carry=0;s.rows=s.rows.map(n=>{const x=n+carry;carry=Math.max(0,x-cap);return Math.min(cap,x);});if(carry>0){s.rows.push(Math.min(cap,carry));carry-=cap;}}
      break;
    }
    case 'snip': {
      s.rows.pop();
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    rows:s.rows.join(',')||'-',
    total:s.rows.reduce((a,b)=>a+b,0)
  };
}
