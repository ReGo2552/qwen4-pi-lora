'use strict';
const editor=document.getElementById('draft'),wall=document.getElementById('published'),indicator=document.getElementById('indicator');
const session=createCaptionSession();
function show(){
  const view=session.snapshot();
  wall.replaceChildren(...view.entries.map(text=>{
    const row=document.createElement('li');
    row.textContent=text;
    return row;
  }));
  indicator.textContent=view.composing?'Composing':'Ready';
}
editor.addEventListener('compositionstart',()=>{session.begin();show();});
editor.addEventListener('compositionend',()=>{session.end();show();});
editor.addEventListener('keydown',event=>{
  if(event.key!=='Enter'||event.shiftKey)return;
  // Never steal Enter from an input method while it owns the candidate list.
  if(!session.mayPublish(event.isComposing))return;
  event.preventDefault();
  if(session.publish(editor.value))editor.value='';
  show();
});
show();
