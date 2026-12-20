const form = document.querySelector("#work");
const input = document.getElementById("case-opening-source");
const output = document.getElementById("case-opening-result");
const statusLine = document.querySelector("#status");
let revision = 0;

async function ask(text) {
  const params = new URLSearchParams({trace: text});
  const response = await fetch("/api/case-opening" + "?" + params);
  if (!response.ok) throw new Error("Request failed: " + response.status);
  const packet = await response.json();
  return packet.summary;
}

document.querySelector("#save-text").addEventListener("click", () => {
  const target = document.createElement("a");
  const tmp = URL.createObjectURL(new Blob([input.value], {type:"text/plain;charset=utf-8"}));
  target.href = tmp;
  target.download = "case-opening.txt";
  target.click();
  setTimeout(() => URL.revokeObjectURL(tmp), 2000);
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
