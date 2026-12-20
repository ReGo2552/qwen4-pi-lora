const api="/api/kiln";
const elt=id=>document.getElementById(id);
const draft=elt("draft"), search=elt("search"), out=elt("rows"), statusLine=elt("notice");
const key="kiln-console.v1/";
let state={rev:-1,rows:[]}, busy=false;
draft.value=localStorage.getItem(key+"draft")??"";
search.value=localStorage.getItem(key+"filter")??"";
function paint(){
 const term=search.value.trim().toLowerCase();
 const nodes=state.rows.filter(x=>x.toLowerCase().includes(term)).map(text=>{
   const li=document.createElement("li");li.textContent=text;return li;
 });
 out.replaceChildren(...nodes);elt("insight").textContent=insight(state.rows);elt("rev").textContent=String(state.rev);
}
function receive(s){if(s.rev>=state.rev){state=s;paint()}}
async function latest(){const r=await fetch(api,{cache:"no-store"});if(!r.ok)throw Error("snapshot");receive(await r.json());}
async function replay(){
 if(state.rev<0||busy)return;
 const cursor=state.rev;
 const response=await fetch(api+"/events?after="+cursor,{cache:"no-store"});if(!response.ok)return;
 const wire=await response.text();
 for(const frame of wire.replaceAll("\r","").split("\n\n")){
   const data=frame.split("\n").find(x=>x.startsWith("data:"));
   if(data && !draft.value)receive(JSON.parse(data.slice(5)));
 }
}
draft.addEventListener("input",()=>localStorage.setItem(key+"draft",draft.value));
search.addEventListener("input",()=>{localStorage.setItem(key+"filter",search.value);paint()});
elt("sync").addEventListener("click",()=>replay().catch(()=>{statusLine.textContent="offline"}));
elt("edit").addEventListener("submit",async e=>{
 e.preventDefault();if(busy||state.rev<0)return;
 const commands=draft.value.split(/\r?\n/).map(x=>x.trim()).filter(Boolean);
 if(!commands.length){statusLine.textContent="empty";return}
 busy=true;
 try{
  const res=await fetch(api+"/batch",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify({base:state.rev,commands})});
  if(!res.ok){statusLine.textContent=res.status===409?"conflict":"invalid";if(res.status===409)await latest();return}
  receive(await res.json());draft.value="";localStorage.removeItem(key+"draft");statusLine.textContent="saved";
 }catch{statusLine.textContent="offline"}finally{busy=false}
});
latest().catch(()=>{statusLine.textContent="offline"});
setInterval(()=>replay().catch(()=>{}),1100);

elt("preview").addEventListener("click",async()=>{
 const commands=draft.value.split(/\r?\n/).map(x=>x.trim()).filter(Boolean);if(!commands.length)return;
 const r=await fetch(api+"/preview",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify({base:state.rev,commands})});
 if(!r.ok){statusLine.textContent="invalid";return}const v=await r.json();
 elt("proposed").replaceChildren(...v.rows.map(text=>{const li=document.createElement("li");li.textContent=text;return li}));
 statusLine.textContent="preview";
});
