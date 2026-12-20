export function initial() {
  return {filled:[]};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'fill': {
      const n=Number(v);if(!s.filled.includes(n))s.filled.push(n);
      break;
    }
    case 'break': {
      let l=Number(v),r=l;if(s.filled.includes(l)){while(s.filled.includes(l-1))l--;while(s.filled.includes(r+1))r++;if(r>=l)s.filled=s.filled.filter(n=>n<l||n>r);}
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    filled:[...s.filled].sort((a,b)=>a-b).join('')||'-',
    bars:(()=>{const a=[];for(let i=1;i<=5;i++){if(!s.filled.includes(i))continue;const l=i;while(s.filled.includes(i+1))i++;if(i>l)a.push(l+'-'+i);}return a.join('/')||'-';})()
  };
}
