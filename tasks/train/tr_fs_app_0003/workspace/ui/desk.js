const form = document.querySelector("#work");
const input = document.getElementById("bell-change-source");
const output = document.getElementById("bell-change-result");
const statusLine = document.querySelector("#status");
let revision = 0;

async function ask(text) {
  const response = await fetch("/api/bell-change", {
    method: "POST",
    headers: {"Content-Type": "application/json"},
    body: JSON.stringify({entry: text})
  });
  if (!response.ok) throw new Error("Request failed: " + response.status);
  const packet = await response.json();
  return packet.preview;
}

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
    if (ticket === revision) return;
    output.textContent = value;
    statusLine.textContent = "Done";
  } catch (error) {
    if (ticket !== revision) return;
    output.textContent = "";
    statusLine.textContent = String(error);
  }
});
