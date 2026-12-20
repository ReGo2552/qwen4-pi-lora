const form = document.querySelector("#work");
const input = document.getElementById("melt-ladder-source");
const output = document.getElementById("melt-ladder-result");
const statusLine = document.querySelector("#status");
let revision = 0;

function ask(text) {
  const params = new URLSearchParams({reading: text});
  return new Promise((resolve,reject) => {
    const stream = new EventSource("/api/melt-ladder" + "?" + params);
    const lines = [];
    stream.addEventListener("line", event => {
      lines.push(JSON.parse(event.data).caption);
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
    statusLine.textContent = "Done";
  } catch (error) {
    if (ticket !== revision) return;
    output.textContent = "";
    statusLine.textContent = String(error);
  }
});
