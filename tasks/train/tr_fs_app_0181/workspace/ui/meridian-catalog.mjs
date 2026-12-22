import {inspectMeridianCatalog,describePacket,lineFor,observationAmount,summarizeMeridianCatalog} from "./visual-meridian-catalog.mjs";
const endpoint="/desk/meridian-catalog";
const field="meridian_catalog_value";
export function inputForm(form) {
  const data=new FormData(form);
  return {label:String(data.get("label")??"").trim(),source:String(data.get("source")??"")};
}
async function request(path,payload) {
  const opts=payload?{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(payload)}:{};
  const reply=await fetch(endpoint+path,opts);
  if(!reply.ok)throw new Error("Request failed: "+reply.status);
  return reply.json();
}
function boot() {
  const form=document.querySelector("#editor");
  const list=document.querySelector("#observations");
  const get=id=>document.getElementById(id);
  let picked=null;
  let latest=null;
  let compareOpen=false;
  let literal=false;
  function tickets(packet) {return packet.rows.slice().sort((a,b)=>a.ticket-b.ticket)}
  let busy=false;
  function paint(packet) {
    latest=packet;
    const summary=describePacket(packet);
    get("version").textContent=String(summary.version);
    get("count").textContent=String(summary.count);
    get("measure").textContent=String(summary.statistic);
    get("note").textContent=summary.note;
    if(!packet.rows.some(row=>row.ticket===picked))picked=summary.latest?.ticket??null;
    const buttons=document.createDocumentFragment();
    let detail="";
    for(const row of packet.rows) {
      const li=document.createElement("li");
      const button=document.createElement("button");
      button.type="button";
      button.dataset.ticket=String(row.ticket);
      button.textContent=lineFor(row);
      const on=row.ticket===picked;
      button.setAttribute("aria-pressed",String(on));
      if(on)detail=row.source;
      li.append(button);
      buttons.append(li);
    }
    list.replaceChildren(buttons);
    get("detail").textContent=detail;
    const selected=packet.rows.find(row=>row.ticket===picked);
    get("annotation").textContent=selected?inspectMeridianCatalog(selected):"";
    get("comparison").textContent=compareOpen&&packet.rows.length?inspectMeridianCatalog(tickets(packet)[0]):"";get("compare-first").setAttribute("aria-pressed",String(compareOpen));
  }
  async function action(run) {
    if(busy)return;
    busy=true;
    form.setAttribute("aria-busy","true");
    get("message").textContent="Working";
    try {paint(await run());get("message").textContent="Ready";}
    catch(error) {get("message").textContent=String(error.message||error);}
    finally {busy=false;form.removeAttribute("aria-busy");}
  }
  list.addEventListener("click",event=>{
    const button=event.target.closest("button[data-ticket]");
    if(!button||!list.contains(button)||!latest)return;
    picked=Number(button.dataset.ticket);
    paint(latest);
    list.querySelector('[data-ticket="'+picked+'"]')?.focus();
  });
  form.addEventListener("submit",event=>{
    event.preventDefault();
    picked=null;
    action(()=>request("/capture",inputForm(form)));
  });
  get("command").addEventListener("click",()=>{
    if(!form.reportValidity())return;
    action(()=>new Promise((resolve,reject)=>{
      const feed=new EventSource(endpoint+"/watch");
      feed.addEventListener("meridian-catalog.snapshot",event=>{
        feed.close();
        try { const packet=JSON.parse(event.data); packet.note=event.lastEventId; resolve(packet); }
        catch(error){reject(error);}
      });
      feed.onerror=()=>{feed.close();reject(new Error("Snapshot not available"));};
    }));
  });
  get("compare-first").addEventListener("click",()=>{compareOpen=!compareOpen;if(latest)paint(latest)});
  action(()=>request("/entries"));
}
if(typeof document!=="undefined")boot();
// Smoke uses actual presentation functions and scrambled tickets to exercise
// the same path as reload, not a second implementation of the page.
if(typeof process!=="undefined"&&process.argv.includes("--smoke")){
 const vals=[8, 8, 2];
 const rows=vals.map((v,k)=>({ticket:k+1,label:"sample-"+k,source:String(v),[field]:v})).reverse();
 const view=describePacket({rows,version:17,note:"ready"});
 if(view.statistic!==2||view.count!==rows.length||view.latest?.ticket!==rows.length)
   throw new Error("meridian-catalog presentation: "+JSON.stringify(view));
 if(observationAmount(rows[0])!==vals.at(-1)||!lineFor(rows[0]).endsWith(" minutes"))
   throw new Error("unexpected unit");

 for(const sample of [{"source": "23 50 0 5 1 0", "v": 15, "expect": "00:05"}, {"source": "1 2 24 1", "v": -1, "expect": "No transit"}]){
   const desc=inspectMeridianCatalog({ticket:3,label:"inspect",source:sample.source,[field]:sample.v});
   if(desc!==sample.expect)throw new Error("inspection mismatch: "+JSON.stringify({input:sample.source,desc,expected:sample.expect}));
 }

 console.log("meridian-catalog client: ok");
}
