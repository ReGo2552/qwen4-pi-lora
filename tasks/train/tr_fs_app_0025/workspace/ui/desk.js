const form = document.querySelector("#work");
const input = document.getElementById("piano-key-source");
const output = document.getElementById("piano-key-result");
const statusLine = document.querySelector("#status");
let revision = 0;

async function ask(text) {
  const response = await fetch("/api/piano-key", {
    method: "POST",
    headers: {"Content-Type": "application/json"},
    body: JSON.stringify({paper: text})
  });
  if (!response.ok) throw new Error("Request failed: " + response.status);
  const packet = await response.json();
  return packet.rendered;
}

document.querySelector("#clip").addEventListener("click", () => {
  const item = document.createElement("li");
  item.textContent = output.textContent;
  document.querySelector("#pins").replaceChildren(item);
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
    statusLine.textContent = value;
    document.dispatchEvent(new CustomEvent("calculated", {detail:value}));
    statusLine.textContent = "Done";
  } catch (error) {
    if (ticket !== revision) return;
    output.textContent = "";
    statusLine.textContent = String(error);
  }
});
