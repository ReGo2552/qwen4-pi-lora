export function mount(part, work) {
  const action = name => part.querySelector('[data-do="'+name+'"]');
  const slots=[null,null];
  function paint(){
    for(let i=0;i<2;i++)action('use'+i).disabled=!slots[i];
  }
  function move(){
    const first=slots[0];slots[0]=slots[1];slots[1]=slots[0];paint();
  }
  for(let i=0;i<2;i++){
    const socket=part.querySelector('[data-socket="'+i+'"]');
    socket.draggable=true;
    socket.ondragstart=e=>e.dataTransfer.setData('text/plain',String(i));
    socket.ondragover=e=>e.preventDefault();
    socket.ondrop=e=>{e.preventDefault();if(e.dataTransfer.getData('text/plain')!==String(i))move();};
    action('save'+i).onclick=()=>{slots[i]=work.snapshot();paint();};
    action('use'+i).onclick=()=>{if(slots[i])work.restore(slots[i]);};
  }
  action('exchange').onclick=move;paint();
  part.dataset.ready='yes';
}
