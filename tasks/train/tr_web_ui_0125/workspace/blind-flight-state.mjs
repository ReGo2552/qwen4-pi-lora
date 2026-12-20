export function initial() {
  return {trial:'',pick:0,closed:false,points:0,total:0,outcome:'idle'};
}

// A command produces a new reading; callers may retain the prior one.
export function change(previous, intent, raw = '') {
  const s = structuredClone(previous);
  const v = String(raw).trim();
  switch (intent) {
    case 'deal': {
      if(!s.trial||s.closed){s.trial=v;s.pick=0;s.closed=false;s.outcome='sealed';}
      break;
    }
    case 'choose': {
      if(s.trial&&!s.closed)s.pick=Number(v);
      break;
    }
    case 'reveal': {
      if(s.trial&&s.pick&&true){const singled=[...s.trial].findIndex(x=>s.trial.indexOf(x)===s.trial.lastIndexOf(x))+1;const good=singled===s.pick;s.total++;s.points+=Number(good);s.closed=true;s.outcome=good?'correct':'miss';}
      break;
    }
    default:
      return previous;
  }
  return s;
}

export function visible(s) {
  return {
    guess:s.pick||'-',
    verdict:s.outcome,
    score:s.points+'/'+s.total
  };
}
