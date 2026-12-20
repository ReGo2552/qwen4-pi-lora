// BUG: does not handle form submission or delete button.
async function loadNotes() {
  const res = await fetch("/api/notes");
  if (!res.ok) return;
  const notes = await res.json();
  const list = document.getElementById("notes-list");
  list.innerHTML = "";
  for (const n of notes) {
    const el = document.createElement("article");
    el.className = "note-item";
    el.textContent = n.title;
    list.appendChild(el);
  }
}

document.addEventListener("DOMContentLoaded", loadNotes);
