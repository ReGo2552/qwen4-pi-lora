const ready=document.querySelector("#attach");
const sheet=document.querySelector("#sheet");
const ticket=new URLSearchParams(location.search).get("ticket");
let attached=false;
window.addEventListener("message",event=>{
  if(!attached||event.source!==parent||event.origin!==location.origin) return;
  const msg=event.data;
  if(msg?.type!=="sample-paint"||msg.ticket!==ticket) return;
  const paint={rose:"#e8c6bb",tea:"#ced9b8"}[msg.palette];
  if(!paint) return;
  document.body.style.backgroundColor=paint;
  document.querySelector("#received").textContent=msg.palette;
  sheet.dataset.palette=msg.palette;
});
ready.addEventListener("click",()=>{
  attached=true;
  ready.disabled=true;
  parent.postMessage({type:"sample-ready",ticket},location.origin);
});
