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
    const response=await fetch("/api/badges",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(fields)});
    if(!response.ok) throw new Error('HTTP '+response.status);
    const payload=await response.json();
    const rows=payload["labels"].map(s=>s.split(",")[0]);

    if(ticket!==sequence) return;
    paint(rows);
    statusNode.textContent=String(rows.length);
  } catch (error) {
    if(ticket===sequence) { paint([]); statusNode.textContent=String(error.message||error); }
  }
});
