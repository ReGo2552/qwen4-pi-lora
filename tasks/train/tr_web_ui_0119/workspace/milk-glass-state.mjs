export function initial() {
  return {tray:[],covers:[]};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'place': {
      if(v&&s.tray.length<3&&!s.tray.includes(v))s.tray.push(v);
      break;
    }
    case 'cap': {
      if(s.tray.includes(v)){if(s.covers.includes(v))s.covers=s.covers.filter(k=>k!==v);else s.covers.push(v);}
      break;
    }
    case 'slide': {
      const i=s.tray.findIndex(k=>!s.covers.includes(k)); if(i>=0)s.tray.push(s.tray.splice(0,1)[0]);
      break;
    }
    case 'remove': {
      s.tray=s.tray.filter(k=>k!==v);s.covers=s.covers.filter(k=>k!==v);
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    tray:s.tray.map(k=>s.covers.includes(k)?'['+k+']':k).join('/')||'-',
    free:3-s.tray.length
  };
}
