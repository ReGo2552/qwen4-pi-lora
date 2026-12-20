const nextButton=document.querySelector("#next"), caption=document.querySelector("#leaf");
let next=null;
async function load(url) {
  nextButton.disabled=true;
  const r=await fetch(url);if(!r.ok)return;
  const item=await r.json();caption.textContent=item.caption;
  const rel=/<([^>]+)>;\s*rel="next"/.exec(r.headers.get("Link")||"");
  next=rel?new URL(rel[1],document.baseURI).href:null;
  nextButton.disabled=next===null;
}
nextButton.addEventListener("click",()=>{if(next)load(next)});
load("/api/leaves?at=cover");
