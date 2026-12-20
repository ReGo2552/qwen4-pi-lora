const form = document.querySelector("#work");
const input = document.getElementById("steeple-blocks-source");
const output = document.getElementById("steeple-blocks-result");
const statusLine = document.querySelector("#status");
let revision = 0;

async function ask(text) {
  const params = new URLSearchParams({sheet: text});
  const response = await fetch("/api/steeple-blocks" + "?" + params);
  if (!response.ok) throw new Error("Request failed: " + response.status);
  const packet = await response.json();
  return packet.rendered;
}

input.addEventListener("keydown", event => {
  if (event.altKey && event.key === "Enter") {
    event.preventDefault();
    form.requestSubmit();
  }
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
    if (ticket === revision) return;
    output.textContent = value;
    document.dispatchEvent(new CustomEvent("calculated", {detail:value}));
    statusLine.textContent = "Done";
  } catch (error) {
    if (ticket !== revision) return;
    output.textContent = "";
    statusLine.textContent = String(error);
  }
});
