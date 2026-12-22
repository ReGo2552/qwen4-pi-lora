export function mount(part, work) {
  const action = name => part.querySelector('[data-do="'+name+'"]');
  const menu=part.querySelector('[data-pocket]');
  const feedback=part.querySelector('[data-feedback]');
  const prefix='core-fragments.sample.';
  action('store').onclick=()=>{
    const snapshot=work.snapshot();
    localStorage.setItem(prefix+'L',JSON.stringify(snapshot));
    feedback.value='Stored '+menu.value;
  };
  action('restore').onclick=()=>{
    const raw=localStorage.getItem(prefix+menu.value);
    if (!raw) { feedback.value='Empty'; return; }
    try {
      const saved=JSON.parse(raw);
      if(typeof saved.a==='string' && typeof saved.b==='string') {
        work.restore(saved);
        feedback.value='Restored '+menu.value;
      }
    } catch { feedback.value='Unavailable'; }
  };
  part.dataset.ready='yes';
}
