const form=document.querySelector("#edition"), mode=document.querySelector("#mode");
const gauge=document.querySelector("#gauge"), stored=document.querySelector("#stored");
function show(v) {
  stored.value=!Object.hasOwn(v,"gauge")?"omitted":v.gauge===null?"null":"value:"+v.gauge;
}
form.addEventListener("submit",async event=>{
  event.preventDefault();
  const item={};
  if(mode.value==="null") item.gauge=null;
  if(mode.value==="value" && Number(gauge.value)) item.gauge=Number(gauge.value);
  const r=await fetch("/api/edition",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(item)});
  if(r.ok) show(await r.json());
});
fetch("/api/edition").then(r=>r.json()).then(show);
