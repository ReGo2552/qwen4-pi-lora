const form = document.querySelector("#work");
const input = document.getElementById("acetate-stack-source");
const output = document.getElementById("acetate-stack-result");
const statusLine = document.querySelector("#status");
let revision = 0;

function ask(text) {
  const params = new URLSearchParams({sheet: text});
  return new Promise((resolve,reject) => {
    const stream = new EventSource("/api/acetate-stack" + "?" + params);
    const lines = [];
    stream.addEventListener("line", event => {
      lines.push(JSON.parse(event.data).view);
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

document.querySelector("#save-text").addEventListener("click", () => {
  const target = document.createElement("a");
  const tmp = URL.createObjectURL(new Blob([input.value], {type:"text/plain;charset=utf-8"}));
  target.href = tmp;
  target.download = "acetate-stack.txt";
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
  const ticket = revision + 1;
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
