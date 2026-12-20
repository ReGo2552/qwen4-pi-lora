export function initial() {
  return {bat:'round',ware:[]};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'bat': {
      s.bat=v;
      break;
    }
    case 'new': {
      if(v&&!s.ware.some(x=>x.name===v))s.ware.push({b:s.bat,name:v,age:0});
      break;
    }
    case 'day': {
      for(const x of s.ware){if(x.b===s.bat)x.age++;}
      break;
    }
    case 'lift': {
      s.ware=s.ware.filter(x=>!(x.b===s.bat&&x.name===v&&x.age>=2));
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    bat:s.bat,
    ware:s.ware.filter(x=>x.b===s.bat).map(x=>x.name+':'+x.age).join('/')||'-',
    total:s.ware.length
  };
}
