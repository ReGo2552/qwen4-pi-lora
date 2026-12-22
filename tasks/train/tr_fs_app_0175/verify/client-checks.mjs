export async function run(page,{expect,viewport}){
 const wait=async()=>{
  await page.waitForFunction(()=>document.querySelector("#message")?.textContent==="Ready"&&!document.querySelector("#editor").hasAttribute("aria-busy"));
 };
 const submit=async(label,raw)=>{
  await page.locator("#label").fill(label);
  await page.locator("#source").fill(raw);
  await Promise.all([
   page.waitForResponse(r=>new URL(r.url()).pathname==="/desk/open-disc/capture"&&r.status()===200),
   page.locator("button[type=submit]").click()
  ]);await wait();
 };
 const actual=async()=>await page.locator("#observations li button").allTextContents();
 const text=(s)=>page.locator(s).textContent();
 await wait();
 expect.equal(await text("#count"),"0","new journal");
 await submit("L","0 0");await submit("M","0 0 1 0 0 1 1 1");await submit("L","0 0 1 0 0 1 1 1");
 expect.equal(JSON.stringify(await actual()),JSON.stringify(["001 / L / 0 edges", "002 / M / 6 edges", "003 / L / 6 edges"]),"domain readings in server order");
 expect.equal(await text("#measure"),"6","intake-ticket statistic");
 await page.getByRole("button",{name:"001 / L / 0 edges",exact:true}).click();
 expect.equal(await text("#detail"),"0 0","selected raw data, not a recalculation");
 await page.locator("#label").fill("L");await page.locator("#source").fill("0 0");
 await Promise.all([
  page.waitForResponse(r=>new URL(r.url()).pathname==="/desk/open-disc/paired-offset"&&r.status()===200),
  page.locator("#command").click()
 ]);await wait();
 expect.equal(await text("#version"),"3","command revision");
 expect.equal(await text("#note"),"6","command feedback");
 expect.equal(JSON.stringify(await actual()),JSON.stringify(["001 / L / 0 edges", "002 / M / 6 edges", "003 / L / 6 edges"]),"command rows");
 await page.reload();await wait();
 expect.equal(await text("#version"),"3","state persists on reload");
 expect.equal(await text("#count"),"3","server count after reload");
 expect.equal(await text("#note"),"","ephemeral command feedback cleared");

 const inspections=[{"source": "0 0 1 0 0 1 1 1", "v": 6, "expect": "0 blocked"}, {"source": "0 0 1 0 3 0", "v": 2, "expect": "1 blocked"}];
 for(const [index,entry] of inspections.entries()){
   await submit("inspection-"+index,entry.source);
   expect.equal(await text("#annotation"),entry.expect,"domain projection of selected ticket");
 }
 const last=inspections.at(-1), previous=inspections[0];
 const before=await text("#version");await page.locator("#source").fill("scratch");await page.locator("#label").fill("different");await page.locator("#copy-to-form").click();expect.equal(await page.locator("#source").inputValue(),last.source,"load selected source");expect.equal(await page.locator("#label").inputValue(),"inspection-1","load selected label");expect.equal(await text("#version"),before,"copy did not commit");

 expect.ok(await page.locator("#source").isVisible() && await page.locator("#measure").isVisible(),"responsive journal controls");
}
