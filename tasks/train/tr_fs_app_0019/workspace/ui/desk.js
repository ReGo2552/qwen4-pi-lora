const form=document.querySelector("#rename");
const select=document.querySelector("#card"), field=document.querySelector("#name");
const current=document.querySelector("#current");
function showChosen() {
  const label=select.selectedOptions[0];
  field.value=label?.textContent ?? "";
  current.value=select.value;
}
function draw(cards,active) {
  select.replaceChildren(...cards.map(c => new Option(c.title,c.id)));
  if (active) select.selectedIndex=0;
  showChosen();
}
select.addEventListener("change",showChosen);
form.addEventListener("submit",async event=>{
  event.preventDefault();
  const id=select.value;
  const r=await fetch("/api/cards/"+encodeURIComponent(id),{method:"PATCH",headers:{"Content-Type":"application/json"},body:JSON.stringify({title:field.value})});
  if(r.ok) draw(await r.json(),id);
});
fetch("/api/cards").then(r=>r.json()).then(cards=>draw(cards,null));
