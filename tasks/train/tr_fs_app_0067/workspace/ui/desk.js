const form = document.querySelector("#work");
const input = document.getElementById("film-notch-source");
const output = document.getElementById("film-notch-result");
const statusLine = document.querySelector("#status");
let revision = 0;

async function ask(text) {
  const params = new URLSearchParams({entry: text});
  const response = await fetch("/api/film-notch" + "?" + params);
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
