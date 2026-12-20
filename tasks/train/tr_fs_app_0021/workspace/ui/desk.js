const deck = document.querySelector("#deck"), add = document.querySelector("#add");
let locked = false;
function show(cards) {
  deck.replaceChildren(...cards.map(({id,label}) => {
    const row = document.createElement("li"), remove = document.createElement("button");
    row.dataset.id = id;
    row.append(label);
    remove.type = "button";
    remove.dataset.remove = "";
    remove.textContent = "Удалить";
    remove.setAttribute("aria-label","Удалить "+label);
    row.append(remove);
    return row;
  }));
}
function rows() { return [...deck.querySelectorAll("li[data-id]")]; }

async function discard(button) {
  if (locked) return;
  const row = button.closest("li[data-id]");
  if (!row) return;
  locked = true;
  const nextId = row.nextElementSibling?.dataset.id;
  try {
    const response = await fetch("/api/deck/"+encodeURIComponent(row.dataset.id),{method:"DELETE"});
    if (!response.ok) return;
    show((await response.json()).cards);
    const next = nextId ? rows().at(0)?.querySelector("button") : null;
    (next || add).focus();
  } finally { locked = false; }
}
deck.addEventListener("click",event=>{
  const button = event.target.closest("button[data-remove]");
  if (button) discard(button);
});
deck.addEventListener("keydown",event=>{
  if (event.key !== "Delete" || event.repeat) return;
  const button = event.target.closest("button[data-remove]");
  if (button) { event.preventDefault(); discard(button); }
});
add.addEventListener("click",async()=>{
  if (locked) return;
  locked = true;
  try {
    const response=await fetch("/api/deck",{method:"POST"});
    if (response.ok) show((await response.json()).cards);
  } finally { locked=false; }
});
fetch("/api/deck").then(response=>response.json()).then(value=>show(value.cards));
