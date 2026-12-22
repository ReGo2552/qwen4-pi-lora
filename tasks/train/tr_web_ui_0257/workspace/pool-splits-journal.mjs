export function mount(part, work) {
  const action = name => part.querySelector('[data-do="'+name+'"]');
  const entries = [];
  const menu = part.querySelector('[data-entries]');
  function fill(index) {
    menu.replaceChildren(...entries.map((item,k)=>{
      const option=document.createElement('option');
      option.value=String(k);
      option.textContent=(k+1)+'. '+item.answer;
      return option;
    }));
    menu.selectedIndex=Math.min(index,entries.length-1);
    action('discard').disabled=!entries.length;
    action('recall').disabled=!entries.length;
  }
  action('add').onclick=()=>{
    entries.push(work.snapshot());
    fill(entries.length-1);
  };
  action('recall').onclick=()=>work.restore(entries[menu.selectedIndex]);
  action('discard').onclick=()=>{
    const pos=menu.selectedIndex;
    entries.splice(entries.length-1,1);
    fill(pos);
  };
  fill(-1);
  part.dataset.ready='yes';
}
