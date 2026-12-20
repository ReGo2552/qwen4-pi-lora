export function initial() {
  return {start:'A',link:{A:'B',B:'C',C:'end'}};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'starting': {
      s.start=v;
      break;
    }
    case 'link': {
      if(s.start!==v)s.link[s.start]=v;
      break;
    }
    case 'snip': {
      s.link[s.start]='end';
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    start:s.start,
    route:(()=>{const p=[];let k=s.start;while(k!=='end'&&!p.includes(k)){p.push(k);k=s.link[k];}return p.concat(k==='end'?'end':'loop:'+k).join('>');})()
  };
}
