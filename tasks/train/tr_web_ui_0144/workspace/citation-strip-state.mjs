export function initial() {
  return {rows:[]};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'cite': {
      const m=/^([^/]+)\/([1-9]\d*)$/.exec(v); if(m&&m[1].trim()){const page=m[2];const n=parseInt(page.charAt(0),10);s.rows.push([m[1].trim(),n]);}
      break;
    }
    case 'cut': {
      s.rows.pop();
      break;
    }
    case 'clear': {
      s.rows=[];
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    strip:s.rows.map(([a,p],i,r)=>i&&r[i-1][0]===a?(p===r[i-1][1]?'ibid':'ibid:'+p):a+':'+p).join(' / ')||'-',
    count:s.rows.length
  };
}
