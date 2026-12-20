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
    const response=await fetch("/export/contacts",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(fields)});
    if(!response.ok) throw new Error('HTTP '+response.status);
    const text=await response.text();
    const rows=text.length===0?[]:text.replace(/\n$/,"").split("\n");

    if(ticket!==sequence) return;
    paint(rows.map(s=>s.split(",").join(" ")));
    statusNode.textContent=String(rows.length);
  } catch (error) {
    if(ticket===sequence) { paint([]); statusNode.textContent=String(error.message||error); }
  }
});
