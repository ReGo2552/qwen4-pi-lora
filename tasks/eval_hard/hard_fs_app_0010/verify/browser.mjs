const api="/api/quotas", mode="etag";
const initial=["art used=0/8 parent=root", "notes used=0/8 parent=root", "root used=0/12 parent=-"], examples=[[["mkdir notes drafts 7", "put drafts a 6", "put art a 4", "put drafts a 6"], ["art used=4/8 parent=root", "drafts used=6/7 parent=notes", "notes used=6/8 parent=root", "root used=10/12 parent=-"]], [["put drafts a 2", "put notes b 4", "rm art a"], ["art used=0/8 parent=root", "drafts used=2/7 parent=notes", "notes used=6/8 parent=root", "root used=6/12 parent=-"]]], summary=["slack=8 in=art", "slack=1 in=drafts", "slack=2 in=notes"], term="PARENT=NOTES";
function stamp(base,commands){
 const headers={"Content-Type":"application/json"};if(mode==="etag")headers["If-Match"]='"'+base+'"';if(mode==="retry")headers["X-Batch-ID"]="external-"+base;
 return {headers,data:mode==="etag"?{commands}:{base,commands}};
}
export async function run(page,{expect,viewport,baseUrl}){
 const all=page.locator("#rows li"), draft=page.locator("#draft"), search=page.locator("#search");
 const wait=async(rev,rows,insight)=>{await page.waitForFunction(([rev,rows,insight])=>{
  const got=[...document.querySelectorAll("#rows li")].map(x=>x.textContent);
  return document.querySelector("#rev")?.textContent===String(rev)&&document.querySelector("#insight")?.textContent===insight&&JSON.stringify(got)===JSON.stringify(rows);
 },[rev,rows,insight],{timeout:5000});expect.equal(JSON.stringify(await all.allTextContents()),JSON.stringify(rows),"revision "+rev+" @"+viewport.width);};
 await wait(0,initial,summary[0]);
 const box=await page.locator("section").evaluateAll(xs=>xs.map(el=>{const r=el.getBoundingClientRect();return {x:r.x,y:r.y,b:r.bottom,w:r.width}}));
 expect.ok(viewport.width>=700 ? box[1].x>=box[0].x+box[0].w-1 : box[1].y>=box[0].b-1,"responsive editor and projection @"+viewport.width);
 const [first,second]=examples;
 await search.fill(term);await draft.fill(first[0].join("\n"));await page.reload();
 await page.waitForFunction(()=>Number(document.querySelector("#rev").textContent)===0);
 expect.equal(await search.inputValue(),term,"restore view filter");
 expect.equal(await draft.inputValue(),first[0].join("\n"),"restore unsubmitted commands");
 if(mode==="preview"){
  await page.locator("#preview").click();await page.waitForFunction(()=>document.querySelector("#notice").textContent==="preview");
  expect.equal(JSON.stringify(await page.locator("#proposed li").allTextContents()),JSON.stringify(first[1]),"preview projection");
  expect.equal(await page.locator("#rev").innerText(),"0","preview does not commit");expect.equal(await draft.inputValue(),first[0].join("\n"),"preview preserves draft");
 }
 await page.locator("#apply").click();
 const filtered=first[1].filter(s=>s.toLowerCase().includes(term.trim().toLowerCase()));
 await wait(1,filtered,summary[1]);expect.equal(await draft.inputValue(),"","clear committed draft");
 await search.fill("");await wait(1,first[1],summary[1]);
 await draft.fill("unfinished local edit");
 const journal=page.waitForRequest(r=>{const u=new URL(r.url());return u.pathname===api+"/events"&&Number(u.searchParams.get("after"))>=1},{timeout:5500});
 const remote=await page.request.post(baseUrl+api+"/batch",stamp(1,second[0]));
 expect.equal(remote.status(),200,"external commit accepted");
 await wait(2,second[1],summary[2]);await journal;
 expect.equal(await draft.inputValue(),"unfinished local edit","remote commit preserves input");
 await page.reload();await wait(2,second[1],summary[2]);expect.equal(await draft.inputValue(),"unfinished local edit","reload retains local edit and committed server data");
 const w=await page.evaluate(()=>[document.documentElement.scrollWidth,innerWidth]);expect.ok(w[0]<=w[1]+1,"no overflow after edits @"+viewport.width);
 // The runner treats *every* HTTP error on its primary page as an unexpected asset failure.
 // Exercise expected domain errors in a second tab and assert the actual 422 status there.
 const other=await page.context().newPage();
 try{await other.goto(baseUrl);await other.waitForFunction(()=>document.querySelector("#rev")?.textContent==="2");
  await other.locator("#draft").fill("not-a-domain-command");
  const pending=other.waitForResponse(r=>r.request().method()==="POST"&&new URL(r.url()).pathname===api+"/batch");
  await other.locator("#apply").click();expect.equal((await pending).status(),422,"domain rejection");
  await other.waitForFunction(()=>document.querySelector("#notice").textContent==="invalid");
  expect.equal(await other.locator("#draft").inputValue(),"not-a-domain-command","preserve invalid batch for correction");
  expect.equal(await other.locator("#rev").innerText(),"2","invalid edit leaves revision alone");
  // Deliver one genuinely stale revision to the real server irrespective of the polling interval.
  const path="**"+api+"/batch";await other.route(path,async route=>{
   const request=route.request(),h={...request.headers()},obj=request.postDataJSON();
   if(mode==="etag")h["if-match"]='"0"';else obj.base=0;
   await route.continue({headers:h,postData:JSON.stringify(obj)});
  });
  await other.locator("#draft").fill(first[0].join("\n"));const stale=other.waitForResponse(r=>r.request().method()==="POST"&&new URL(r.url()).pathname===api+"/batch");
  await other.locator("#apply").click();expect.equal((await stale).status(),409,"real stale write rejected");
  await other.waitForFunction(()=>document.querySelector("#notice").textContent==="conflict");
  expect.equal(await other.locator("#draft").inputValue(),first[0].join("\n"),"retain draft on conflict");await other.unroute(path);
 }finally{await other.close()}
}
