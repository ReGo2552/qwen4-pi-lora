export function mount(part, work) {
  const action = name => part.querySelector('[data-do="'+name+'"]');
  let saved=null;
  const report=part.querySelector('[data-match]');
  const details=part.querySelector('[data-source]');
  action('imprint').onclick=()=>{
    saved=work.snapshot();
    details.textContent=[saved.a,saved.b].join('\n');
    report.value='';
  };
  action('check').onclick=()=>{
    if(!saved){report.value='empty';return;}
    const now=work.snapshot();
    report.value=(now===saved)?'equal':'different';
  };
  part.dataset.ready='yes';
}
