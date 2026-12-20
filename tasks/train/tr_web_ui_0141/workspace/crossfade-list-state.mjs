export function initial() {
  return {tracks:[],seam:3};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'track': {
      const x=Number(v); if(v&&Number.isInteger(x)&&x>0)s.tracks.push(x);
      break;
    }
    case 'seam': {
      const x=Number(v);if(v&&Number.isInteger(x)&&x>=0&&x<=10)s.seam=Math.max(1,x);
      break;
    }
    case 'remove': {
      s.tracks.pop();
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    total:s.tracks.reduce((t,x,i,a)=>t+x-(i?Math.min(s.seam,Math.floor(a[i-1]/2),Math.floor(x/2)):0),0),
    joins:Math.max(0,s.tracks.length-1)
  };
}
