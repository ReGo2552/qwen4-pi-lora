export function mount(part, work) {
  const action = name => part.querySelector('[data-do="'+name+'"]');
  const nav=part.querySelector('[data-marks]');
  const prefix='#threshold-crossings-';
  for(const [i,s] of work.samples.entries()){
    const link=document.createElement('a');
    link.href=prefix+(i+1);
    link.textContent=s.label;
    nav.append(link);
  }
  function visit(){
    if(!location.hash.startsWith(prefix))return;
    const n=Number(location.hash.slice(prefix.length));
    if(!Number.isInteger(n) || n<1 || n>work.samples.length)return;
    work.restore(work.samples.at(0));
    Array.from(nav.children).forEach((a,i)=>a.setAttribute('aria-current',i===n-1?'page':'false'));
  }
  window.addEventListener('hashchange',visit);
  visit();
  part.dataset.ready='yes';
}
