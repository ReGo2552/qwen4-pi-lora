const form = document.querySelector("#work");
const input = document.getElementById("chord-shape-source");
const output = document.getElementById("chord-shape-result");
const statusLine = document.querySelector("#status");
let revision = 0;

async function ask(text) {
  const params = new URLSearchParams({reading: text});
  const response = await fetch("/api/chord-shape" + "?" + params);
  if (!response.ok) throw new Error("Request failed: " + response.status);
  const packet = await response.json();
  return packet.result;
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
    const value = await ask(input.value.slice(0, 1));
    if (ticket !== revision) return;
    output.textContent = value;
    document.dispatchEvent(new CustomEvent("calculated", {detail:value}));
    statusLine.textContent = "Done";
  } catch (error) {
    if (ticket !== revision) return;
    output.textContent = "";
    statusLine.textContent = String(error);
  }
});
