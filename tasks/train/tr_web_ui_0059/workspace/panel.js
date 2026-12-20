'use strict';
const selector=document.getElementById('plate'),caption=document.getElementById('caption');
const compact=document.getElementById('mobile'),image=document.getElementById('proof');
function update(){
  const view=getPlate(selector.value);
  compact.srcset=view.compact;
  image.src=view.wide;
  image.alt='Reed';
  caption.textContent=view.title;
}
selector.addEventListener('change',update);
document.getElementById('sample').addEventListener('click',()=>{selector.value='reed';update();});
update();
