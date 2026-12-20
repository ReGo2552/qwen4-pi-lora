'use strict';
const form=document.querySelector('#controls');
const results=document.querySelector('#results');
const statusNode=document.querySelector('#status');
function paint(rows) {
  const frag=document.createDocumentFragment();
  for (const value of rows) {
    const item=document.createElement("li"); item.textContent=value; frag.append(item);
  }
  results.replaceChildren(frag);
}

let sequence=0;
form.addEventListener("submit", async event => {
  event.preventDefault();
  const ticket=++sequence;
  const fields=Object.fromEntries(new FormData(form));
  statusNode.textContent="…";
  try {
    const u=new URL("/events/observations",location.origin);u.search=new URLSearchParams(fields).toString();
    const rows=await new Promise((resolve,reject)=>{
      const got=[];let complete=false;const stream=new EventSource(u);
      stream.addEventListener("revision",event=>{got.unshift(JSON.parse(event.data)); if(ticket===sequence){paint(got);statusNode.textContent="…";}});
      stream.addEventListener("done",()=>{complete=true;resolve(got);});
      stream.onerror=()=>{stream.close();if(!complete)reject(new Error("Stream interrupted"));};
    });

    if(ticket!==sequence) return;
    paint(rows);
    statusNode.textContent=String(rows.length);
  } catch (error) {
    if(ticket===sequence) { paint([]); statusNode.textContent=String(error.message||error); }
  }
});
