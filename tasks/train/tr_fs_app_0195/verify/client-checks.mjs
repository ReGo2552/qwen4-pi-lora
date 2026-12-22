export async function run(page,{expect,viewport}){
 const wait=async()=>{
  await page.waitForFunction(()=>document.querySelector("#message")?.textContent==="Ready"&&!document.querySelector("#editor").hasAttribute("aria-busy"));
 };
 const submit=async(label,raw)=>{
  await page.locator("#label").fill(label);
  await page.locator("#source").fill(raw);
  await Promise.all([
   page.waitForResponse(r=>new URL(r.url()).pathname==="/desk/mid-side-headroom/capture"&&r.status()===200),
   page.locator("button[type=submit]").click()
  ]);await wait();
 };
 const actual=async()=>await page.locator("#observations li button").allTextContents();
 const text=(s)=>page.locator(s).textContent();
 await wait();
 expect.equal(await text("#count"),"0","new journal");
 await submit("L","0 0 0");await submit("M","10 5 5 10 5 -10 -3");await submit("L","10 5 5 10 5 -10 -3");
 expect.equal(JSON.stringify(await actual()),JSON.stringify(["001 / L / 0 frames", "002 / M / 2 frames", "003 / L / 2 frames"]),"domain readings in server order");
 expect.equal(await text("#measure"),"2","intake-ticket statistic");
 await page.getByRole("button",{name:"001 / L / 0 frames",exact:true}).click();
 expect.equal(await text("#detail"),"0 0 0","selected raw data, not a recalculation");
 await page.locator("#label").fill("L");await page.locator("#source").fill("0 0 0");
 await Promise.all([
  page.waitForResponse(r=>new URL(r.url()).pathname==="/desk/mid-side-headroom/local-rewind"&&r.status()===200),
  page.locator("#command").click()
 ]);await wait();
 expect.equal(await text("#version"),"4","command revision");
 expect.equal(await text("#note"),"","command feedback");
 expect.equal(JSON.stringify(await actual()),JSON.stringify(["001 / L / 0 frames", "002 / M / 2 frames"]),"command rows");
 await page.reload();await wait();
 expect.equal(await text("#version"),"4","state persists on reload");
 expect.equal(await text("#count"),"2","server count after reload");
 expect.equal(await text("#note"),"","ephemeral command feedback cleared");

 const inspections=[{"source": "10 5 5 10 5 -10 -3", "v": 2, "expect": "2:L"}, {"source": "0 0 0", "v": 0, "expect": "Clear"}];
 for(const [index,entry] of inspections.entries()){
   await submit("inspection-"+index,entry.source);
   expect.equal(await text("#annotation"),entry.expect,"domain projection of selected ticket");
 }
 const last=inspections.at(-1), previous=inspections[0];
 const before=await text("#version");await page.locator("#source").fill("scratch");await page.locator("#label").fill("different");await page.locator("#copy-to-form").click();expect.equal(await page.locator("#source").inputValue(),last.source,"load selected source");expect.equal(await page.locator("#label").inputValue(),"inspection-1","load selected label");expect.equal(await text("#version"),before,"copy did not commit");

 expect.ok(await page.locator("#source").isVisible() && await page.locator("#measure").isVisible(),"responsive journal controls");
}
