export function initial() {
  return {axis:'u',u:0,v:0,points:[]};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'axis': {
      s.axis=v;
      break;
    }
    case 'move': {
      const d=Number(v);if(v&&Number.isInteger(d)&&Math.abs(d)<=5)s[s.axis]=Math.min(5,Math.max(-5,s[s.axis]+d));
      break;
    }
    case 'cross': {
      if(!s.points.some(p=>p[0]===s.u&&p[1]===s.v))s.points.push([s.u,s.v]);
      break;
    }
    case 'snap': {
      let best=null,dist=Infinity;for(const p of s.points){const d=Math.abs(p[0]-s.u)+Math.abs(p[1]-s.v);if(d<=dist){best=p;dist=d;}}if(best)[s.u,s.v]=best;
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    reading:s.u+'/'+s.v,
    points:s.points.map(p=>p.join(':')).join(' ')||'-'
  };
}
