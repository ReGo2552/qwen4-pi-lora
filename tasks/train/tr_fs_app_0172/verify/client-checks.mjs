export async function run(page,{expect,viewport}){
 const wait=async()=>{
  await page.waitForFunction(()=>document.querySelector("#message")?.textContent==="Ready"&&!document.querySelector("#editor").hasAttribute("aria-busy"));
 };
 const submit=async(label,raw)=>{
  await page.locator("#label").fill(label);
  await page.locator("#source").fill(raw);
  await Promise.all([
   page.waitForResponse(r=>new URL(r.url()).pathname==="/desk/hue-fan/capture"&&r.status()===200),
   page.locator("button[type=submit]").click()
  ]);await wait();
 };
 const actual=async()=>await page.locator("#observations li button").allTextContents();
 const text=(s)=>page.locator(s).textContent();
 await wait();
 expect.equal(await text("#count"),"0","new journal");
 await submit("L","90 90");await submit("M","0 90 180 270");await submit("L","0 90 180 270");
 expect.equal(JSON.stringify(await actual()),JSON.stringify(["001 / L / 0 degrees", "002 / M / 270 degrees", "003 / L / 270 degrees"]),"domain readings in server order");
 expect.equal(await text("#measure"),"2","intake-ticket statistic");
 await page.getByRole("button",{name:"001 / L / 0 degrees",exact:true}).click();
 expect.equal(await text("#detail"),"90 90","selected raw data, not a recalculation");
 await page.locator("#label").fill("L");await page.locator("#source").fill("90 90");
 await Promise.all([
  page.waitForResponse(r=>new URL(r.url()).pathname==="/desk/hue-fan/dry-run"&&r.status()===200),
  page.locator("#command").click()
 ]);await wait();
 expect.equal(await text("#version"),"3","command revision");
 expect.equal(await text("#note"),"0","command feedback");
 expect.equal(JSON.stringify(await actual()),JSON.stringify(["001 / L / 0 degrees", "002 / M / 270 degrees", "003 / L / 270 degrees"]),"command rows");
 await page.reload();await wait();
 expect.equal(await text("#version"),"3","state persists on reload");
 expect.equal(await text("#count"),"3","server count after reload");
 expect.equal(await text("#note"),"","ephemeral command feedback cleared");

 const inspections=[{"source": "355 -2 5", "v": 10, "expect": "350 deg free"}, {"source": "90 90", "v": 0, "expect": "360 deg free"}];
 for(const [index,entry] of inspections.entries()){
   await submit("inspection-"+index,entry.source);
   expect.equal(await text("#annotation"),entry.expect,"domain projection of selected ticket");
 }
 const last=inspections.at(-1), previous=inspections[0];
 await page.locator("#toggle-source").click();expect.equal(await text("#annotation"),last.source,"literal source view");await page.locator("#toggle-source").click();expect.equal(await text("#annotation"),last.expect,"domain mode restored");

 expect.ok(await page.locator("#source").isVisible() && await page.locator("#measure").isVisible(),"responsive journal controls");
}
