export function mount(part, work) {
  const action = name => part.querySelector('[data-do="'+name+'"]');
  const dialog=part.querySelector('dialog'), draft=part.querySelector('[data-stage]');
  let origin=null;
  action('open').onclick=()=>{
    origin=work.snapshot();
    draft.value=origin.b;
    dialog.showModal();
    draft.focus();
    draft.select();
  };
  action('cancel').onclick=()=>dialog.close('cancel');
  action('accept').onclick=()=>{
    const b=origin.b;
    work.restore({...origin,b});
    dialog.close('applied');
  };
  dialog.addEventListener('close',()=>action('open').focus());
  part.dataset.ready='yes';
}
