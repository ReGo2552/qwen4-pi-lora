export function mount(part, work) {
  const action = name => part.querySelector('[data-do="'+name+'"]');
  let stamps=[],i=-1;
  function status(){
    action('back').disabled=i<=0;
    action('forward').disabled=i>=stamps.length-1;
    part.querySelector('[data-revision]').value=String(i+1)+'/'+stamps.length;
  }
  action('stamp').onclick=()=>{
    stamps.splice(stamps.length);
    stamps.push(work.snapshot());
    i=stamps.length-1;
    status();
  };
  action('back').onclick=()=>{if(i>0)work.restore(stamps[--i]);status();};
  action('forward').onclick=()=>{if(i+1<stamps.length)work.restore(stamps[++i]);status();};
  status();
  part.dataset.ready='yes';
}
