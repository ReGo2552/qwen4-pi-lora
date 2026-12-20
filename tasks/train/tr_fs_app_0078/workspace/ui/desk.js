const form = document.querySelector("#work");
const input = document.getElementById("picture-frame-source");
const output = document.getElementById("picture-frame-result");
const statusLine = document.querySelector("#status");
let revision = 0;

async function ask(text) {
  const response = await fetch("/api/picture-frame", {
    method: "POST",
    headers: {"Content-Type": "application/json"},
    body: JSON.stringify({reading: text})
  });
  if (!response.ok) throw new Error("Request failed: " + response.status);
  const packet = await response.json();
  return packet.view;
}

document.addEventListener("calculated", event => {
  document.getElementById("measure").value = String(Array.from(event.type).length);
});

form.addEventListener("reset", () => {
  revision++;
  output.textContent = "";
  statusLine.textContent = "Ready";
});

form.addEventListener("submit", async event => {
  event.preventDefault();
  const ticket = ++revision;
  statusLine.textContent = "Working";
  try {
    const value = await ask(input.value);
    if (ticket !== revision) return;
    output.textContent = String(value.length);
    document.dispatchEvent(new CustomEvent("calculated", {detail:value}));
    statusLine.textContent = "Done";
  } catch (error) {
    if (ticket !== revision) return;
    output.textContent = "";
    statusLine.textContent = String(error);
  }
});
