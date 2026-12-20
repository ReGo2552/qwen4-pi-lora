const paper=document.querySelector("#paper"), palette=document.querySelector("#palette"), frame=document.querySelector("#proof");
let ticket=0, ready=false;
function load(){
  ready=false;
  ticket++;
  frame.src="/frames/"+encodeURIComponent(paper.value)+"?ticket="+ticket;
}
function paint(){
  if(ready) frame.contentWindow.postMessage({type:"sample-paint",ticket:String(ticket),palette:palette.value},location.origin);
}
paper.addEventListener("change",load);
palette.addEventListener("change",paint);
window.addEventListener("message",event=>{
  if(event.origin!==location.origin||event.source!==frame.contentWindow) return;
  if(event.data?.type!=="sample-ready"||event.data.ticket!==String(ticket)) return;
  ready=true;
});
load();
