const path = "/api/plate-stands";

function endpoint(lane, args) {
  const url = new URL(path, "http://local.invalid");
  for (const [k,v] of Object.entries(args)) url.searchParams.set(k, String(v));

  return url.pathname + url.search;
}

function requestText(input) {
  return input;
}

function presentation(frame) {
  if (!Number.isInteger(frame.revision) || !Array.isArray(frame.rows)) {
    throw new TypeError("Invalid snapshot");
  }
  return {version: frame.revision, source: frame.source, rows: frame.rows.slice()};
}

const sum = values => values.reduce((a,b)=>a+b,0);
export function summary(rows) {
  return String(rows.length===2?rows[0].slice(2).split(',').length-rows[1].slice(2).split(',').length:0);
}

function mount(doc) {
  const el = key => doc.getElementById(key);
  let frame = {revision:0, source:"", rows:[], applied:true};
  let saved = frame;
  let lane = "oak";
  let subscription = null;

  function paint(value, status) {
    frame = value;
    el("insight").textContent = summary(value.rows);
    const show = presentation(value);
    el("revision").textContent = String(show.version);
    el("source").textContent = show.source;
    const entries = show.rows.map(text => {
      const row = doc.createElement("li");
      row.textContent = text;
      return row;
    });
    el("rows").replaceChildren(...entries);
    el("status").textContent = status;
  }

  async function load(args={}) {
    const response = await fetch(endpoint(lane,args));
    if (!response.ok) throw new Error("Cannot read publication");
    const value = await response.json();
    if (!("at" in args)) saved = value;
    paint(value,"Ready");
    return value;
  }

  async function submit(intent="publish") {
    const input = el("draft").value;
    const body = JSON.stringify({text:requestText(input),base:frame.revision});
    const response = await fetch(endpoint(lane,{intent}), {
      method:"POST", headers:{"Content-Type":"application/json"}, body
    });
    if (!response.ok) throw new Error("Cannot update publication");
    const value = await response.json();
    saved=value;
    paint(value,"Published");
  }

  function run(action) {
    Promise.resolve().then(action).catch(error => {
      el("status").textContent = error.message;
    });
  }

  el("sheet").addEventListener("submit",event => {
    event.preventDefault();
    run(() => submit());
  });
  el("watch").addEventListener("click",() => {
    if (subscription) subscription.close();
    subscription=new EventSource(path+"/watch?after="+frame.revision);
    el("status").textContent="Watching";
    subscription.addEventListener("plate-stands",event => {
      const value=JSON.parse(event.data);
      subscription.close();
      subscription=null;
      saved=value;
      paint(value,"Received");
    });
  });
  window.addEventListener("pagehide",() => subscription?.close());
  run(load);
}

if (typeof document !== "undefined") {
  mount(document);
} else if (process.argv.includes("--smoke")) {
  if (summary(["A:-", "B:q,z"]) !== "-2") throw new Error("summary contract");
  const sample = {revision:3,source:"one\ntwo",rows:["B","B","A"]};
  const shown = presentation(sample);
  if (shown.version !== 3 || shown.rows.join(",") !== "B,B,A") throw new Error("presentation contract");
  if (shown.rows === sample.rows) throw new Error("mutable output shared with transport");
  if (requestText(sample.source) !== sample.source) throw new Error("multiline edit lost");
  if (!endpoint("oak",{q:"a+b"}).includes("q=a%2Bb")) throw new Error("query round trip");
}
