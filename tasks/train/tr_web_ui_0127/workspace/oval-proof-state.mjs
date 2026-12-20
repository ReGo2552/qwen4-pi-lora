export function initial() {
  return {which:'inner',inner:0,outer:0,coupled:false};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'wheel': {
      s.which=v;
      break;
    }
    case 'couple': {
      s.coupled=!s.coupled;
      break;
    }
    case 'turn': {
      const d=Number(v);if(v&&Number.isInteger(d)){const other=s.which==='inner'?'outer':'inner';s[s.which]=((s[s.which]+d)%12+12)%12;if(s.coupled)s[other]=((s[other]+d)%12+12)%12;}
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    inner:s.inner,
    outer:s.outer,
    gap:(s.outer-s.inner+12)%12
  };
}
