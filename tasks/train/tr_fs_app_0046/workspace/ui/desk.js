const form = document.querySelector("#work");
const input = document.getElementById("phone-keypad-source");
const output = document.getElementById("phone-keypad-result");
const statusLine = document.querySelector("#status");
let revision = 0;

function ask(text) {
  const params = new URLSearchParams({reading: text});
  return new Promise((resolve,reject) => {
    const stream = new EventSource("/api/phone-keypad" + "?" + params);
    const lines = [];
    stream.addEventListener("line", event => {
      lines.push(JSON.parse(event.data).rendered);
    });
    stream.addEventListener("complete", () => {
      stream.close();
      resolve(lines.join("\n"));
    });
    stream.onerror = () => {
      stream.close();
      reject(new Error("Stream ended before completion"));
    };
  });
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
  const ticket = ++revision;
  statusLine.textContent = "Working";
  try {
    const value = await ask(input.defaultValue);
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
