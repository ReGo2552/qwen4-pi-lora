export function initial() {
  return {raw:0, light:0, mesh:false, sealed:[]};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'expose': {
      const t=Number(v); if(Number.isInteger(t)&&t>=1&&t<=12) {s.raw+=t; s.light+=s.mesh?Math.ceil(t/2):t;}
      break;
    }
    case 'shade': {
      s.mesh=!s.mesh;
      break;
    }
    case 'seal': {
      if(s.raw>0){s.sealed.push(s.raw+'/'+s.light);s.raw=0;s.light=0;}
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    mesh:s.mesh?'on':'off',
    open:s.raw+'/'+s.light,
    frames:s.sealed.join(' ')||'-'
  };
}
