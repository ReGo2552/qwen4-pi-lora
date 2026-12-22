export async function run(page,{expect,viewport}){
 const wait=async()=>{
  await page.waitForFunction(()=>document.querySelector("#message")?.textContent==="Ready"&&!document.querySelector("#editor").hasAttribute("aria-busy"));
 };
 const submit=async(label,raw)=>{
  await page.locator("#label").fill(label);
  await page.locator("#source").fill(raw);
  await Promise.all([
   page.waitForResponse(r=>new URL(r.url()).pathname==="/desk/proof-latency/capture"&&r.status()===200),
   page.locator("button[type=submit]").click()
  ]);await wait();
 };
 const actual=async()=>await page.locator("#observations li button").allTextContents();
 const text=(s)=>page.locator(s).textContent();
 await wait();
 expect.equal(await text("#count"),"0","new journal");
 await submit("L","revise:x:4 pass:x:9");await submit("M","open:a:1 open:b:3 pass:b:6 pass:a:8");await submit("L","open:a:1 open:b:3 pass:b:6 pass:a:8");
 expect.equal(JSON.stringify(await actual()),JSON.stringify(["001 / L / 0 minutes", "002 / M / 10 minutes", "003 / L / 10 minutes"]),"domain readings in server order");
 expect.equal(await text("#measure"),"10","intake-ticket statistic");
 await page.getByRole("button",{name:"001 / L / 0 minutes",exact:true}).click();
 expect.equal(await text("#detail"),"revise:x:4 pass:x:9","selected raw data, not a recalculation");
 await page.locator("#label").fill("L");await page.locator("#source").fill("revise:x:4 pass:x:9");
 await Promise.all([
  page.waitForResponse(r=>new URL(r.url()).pathname==="/desk/proof-latency/dry-run"&&r.status()===200),
  page.locator("#command").click()
 ]);await wait();
 expect.equal(await text("#version"),"3","command revision");
 expect.equal(await text("#note"),"0","command feedback");
 expect.equal(JSON.stringify(await actual()),JSON.stringify(["001 / L / 0 minutes", "002 / M / 10 minutes", "003 / L / 10 minutes"]),"command rows");
 await page.reload();await wait();
 expect.equal(await text("#version"),"3","state persists on reload");
 expect.equal(await text("#count"),"3","server count after reload");
 expect.equal(await text("#note"),"","ephemeral command feedback cleared");

 const inspections=[{"source": "revise:x:4 pass:x:9", "v": 0, "expect": "Finished"}, {"source": "open:k:0", "v": 0, "expect": "k"}];
 for(const [index,entry] of inspections.entries()){
   await submit("inspection-"+index,entry.source);
   expect.equal(await text("#annotation"),entry.expect,"domain projection of selected ticket");
 }
 const last=inspections.at(-1), previous=inspections[0];
 await page.locator("#inspect-previous").click();expect.equal(await text("#annotation"),previous.expect,"previous intake ticket");await page.locator("#inspect-next").click();expect.equal(await text("#annotation"),last.expect,"returned to latest ticket");expect.ok(await page.locator("#inspect-next").isDisabled(),"end clamps navigation");

 expect.ok(await page.locator("#source").isVisible() && await page.locator("#measure").isVisible(),"responsive journal controls");
}
