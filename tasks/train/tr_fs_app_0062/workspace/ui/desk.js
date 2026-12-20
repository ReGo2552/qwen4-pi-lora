const form=document.querySelector("#preview"), source=document.querySelector("#source");
const result=document.querySelector("#result"), state=document.querySelector("#state");
form.addEventListener("submit",async e=>{
  e.preventDefault();
  const r=await fetch("/api/projection",{method:"POST",headers:{"Content-Type":"text/plain;charset=utf-8"},body:source.value});
  if(r.status===204){await r.json();result.textContent="";state.value="blank";return;}
  if(!r.ok)return;
  const item=await r.json();result.textContent=item.text;state.value="shown";
});
