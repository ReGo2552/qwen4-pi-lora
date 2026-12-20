const form = document.querySelector("#work");
const input = document.getElementById("colored-socks-source");
const output = document.getElementById("colored-socks-result");
const statusLine = document.querySelector("#status");
let revision = 0;

async function ask(text) {
  const response = await fetch("/api/colored-socks", {
    method: "POST",
    headers: {"Content-Type": "application/json"},
    body: JSON.stringify({input: text})
  });
  if (!response.ok) throw new Error("Request failed: " + response.status);
  const packet = await response.json();
  return packet.view;
}

document.querySelector("#sample-button").addEventListener("click", () => {
  input.value += "3 2 2 2";
  input.focus();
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
    const value = await ask(input.name);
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
