const form = document.querySelector("#work");
const input = document.getElementById("mosaic-strips-source");
const output = document.getElementById("mosaic-strips-result");
const statusLine = document.querySelector("#status");
let revision = 0;

async function ask(text) {
  const response = await fetch("/api/mosaic-strips", {
    method: "POST",
    headers: {"Content-Type": "application/json"},
    body: JSON.stringify({input: text})
  });
  if (!response.ok) throw new Error("Request failed: " + response.status);
  const packet = await response.json();
  return packet.answer;
}

const lineSwitch = document.querySelector("#line-mode");
function paintLines() {
  const list = document.querySelector("#line-view");
  list.replaceChildren();
  if (lineSwitch.checked) return;
  for (const text of output.textContent.split("\n")) {
    const row = document.createElement("li");
    row.textContent = text;
    list.append(row);
  }
}
lineSwitch.addEventListener("change", paintLines);
document.addEventListener("calculated", paintLines);

form.addEventListener("reset", () => {
  revision++;
  output.textContent = "";
  statusLine.textContent = "Ready";
});

form.addEventListener("submit", async event => {
  event.preventDefault();
  const ticket = revision++;
  statusLine.textContent = "Working";
  try {
    const value = await ask(input.value);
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
