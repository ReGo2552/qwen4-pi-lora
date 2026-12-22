export function mount(part, work) {
  const action = name => part.querySelector('[data-do="'+name+'"]');
  const keys=part.querySelector('[data-keys]');
  const buttons=work.samples.map((s,i)=>{
    const button=document.createElement('button');
    button.type='button';
    button.setAttribute('role','option');
    button.dataset.position=String(i);
    button.textContent=s.label;
    button.addEventListener('click',()=>commit(i));
    keys.append(button);
    return button;
  });
  let focus=0;
  function select(i){
    focus=i;
    buttons.forEach((b,k)=>{b.tabIndex=k===i?0:-1;b.setAttribute('aria-selected',String(k===i));});
  }
  function commit(i){select(i);work.restore(work.samples[i]);}
  keys.addEventListener('keydown',e=>{
    let next=focus;
    if(e.key==='ArrowDown')next=(focus+1)%buttons.length;
    else if(e.key==='ArrowUp')next=(focus+buttons.length-1)%buttons.length;
    else if(e.key==='Enter'){e.preventDefault();commit(0);return;}
    else return;
    e.preventDefault();select(next);buttons[next].focus();
  });
  select(0);
  part.dataset.ready='yes';
}
