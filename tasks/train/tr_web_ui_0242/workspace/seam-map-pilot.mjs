export function mount(part, work) {
  const action = name => part.querySelector('[data-do="'+name+'"]');
  const reel=[];let cursor=0;
  const clock=part.querySelector('[data-clock]');
  function drawClock(){clock.value=reel.length?(cursor+1)+'/'+reel.length:'0/0';}
  action('capture').onclick=()=>{
    reel.push(work.snapshot());
    cursor=reel.length-1;
    drawClock();
  };
  action('rewind').onclick=()=>{
    if(!reel.length)return;
    cursor=0;
    work.restore(reel[cursor]);
    drawClock();
  };
  action('step').onclick=()=>{
    if(!reel.length)return;
    cursor=(cursor+1)%Math.max(1,reel.length-1);
    work.restore(reel[cursor]);
    drawClock();
  };
  drawClock();
  part.dataset.ready='yes';
}
