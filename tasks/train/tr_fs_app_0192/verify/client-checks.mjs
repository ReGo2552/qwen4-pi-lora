export async function run(page,{expect,viewport}){
 const wait=async()=>{
  await page.waitForFunction(()=>document.querySelector("#message")?.textContent==="Ready"&&!document.querySelector("#editor").hasAttribute("aria-busy"));
 };
 const submit=async(label,raw)=>{
  await page.locator("#label").fill(label);
  await page.locator("#source").fill(raw);
  await Promise.all([
   page.waitForResponse(r=>new URL(r.url()).pathname==="/desk/harp-pedals/capture"&&r.status()===200),
   page.locator("button[type=submit]").click()
  ]);await wait();
 };
 const actual=async()=>await page.locator("#observations li button").allTextContents();
 const text=(s)=>page.locator(s).textContent();
 await wait();
 expect.equal(await text("#count"),"0","new journal");
 await submit("L","0 0");await submit("M","1 -1 0 0 0 0 0 1 1");await submit("L","1 -1 0 0 0 0 0 1 1");
 expect.equal(JSON.stringify(await actual()),JSON.stringify(["001 / L / 0 strings", "002 / M / 4 strings", "003 / L / 4 strings"]),"domain readings in server order");
 expect.equal(await text("#measure"),"4","intake-ticket statistic");
 await page.getByRole("button",{name:"001 / L / 0 strings",exact:true}).click();
 expect.equal(await text("#detail"),"0 0","selected raw data, not a recalculation");
 await page.locator("#label").fill("L");await page.locator("#source").fill("0 0");
 await Promise.all([
  page.waitForResponse(r=>new URL(r.url()).pathname==="/desk/harp-pedals/seal"&&r.status()===200),
  page.locator("#command").click()
 ]);await wait();
 expect.equal(await text("#version"),"4","command revision");
 expect.equal(await text("#note"),"sealed","command feedback");
 expect.equal(JSON.stringify(await actual()),JSON.stringify(["001 / L / 0 strings", "002 / M / 4 strings", "003 / L / 4 strings"]),"command rows");
 await page.reload();await wait();
 expect.equal(await text("#version"),"4","state persists on reload");
 expect.equal(await text("#count"),"3","server count after reload");
 expect.equal(await text("#note"),"","ephemeral command feedback cleared");

 const inspections=[{"source": "0 0 0 0 0 0 0 3 4", "v": 1, "expect": "3"}, {"source": "1 -1 0 0 0 0 0 1 1", "v": 4, "expect": "All playable"}];
 for(const [index,entry] of inspections.entries()){
   await submit("inspection-"+index,entry.source);
   expect.equal(await text("#annotation"),entry.expect,"domain projection of selected ticket");
 }
 const last=inspections.at(-1), previous=inspections[0];
 await page.locator("#toggle-source").click();expect.equal(await text("#annotation"),last.source,"literal source view");await page.locator("#toggle-source").click();expect.equal(await text("#annotation"),last.expect,"domain mode restored");

 expect.ok(await page.locator("#source").isVisible() && await page.locator("#measure").isVisible(),"responsive journal controls");
}
