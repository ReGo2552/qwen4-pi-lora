const form = document.querySelector("#work");
const input = document.getElementById("sunlit-bench-source");
const output = document.getElementById("sunlit-bench-result");
const statusLine = document.querySelector("#status");
let revision = 0;

function ask(text) {
  const params = new URLSearchParams({sheet: text});
  return new Promise((resolve,reject) => {
    const stream = new EventSource("/api/sunlit-bench" + "?" + params);
    const lines = [];
    stream.addEventListener("line", event => {
      lines.push(JSON.parse(event.data).preview);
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
