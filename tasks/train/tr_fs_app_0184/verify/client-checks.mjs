export async function run(page,{expect,viewport}){
 const wait=async()=>{
  await page.waitForFunction(()=>document.querySelector("#message")?.textContent==="Ready"&&!document.querySelector("#editor").hasAttribute("aria-busy"));
 };
 const submit=async(label,raw)=>{
  await page.locator("#label").fill(label);
  await page.locator("#source").fill(raw);
  await Promise.all([
   page.waitForResponse(r=>new URL(r.url()).pathname==="/desk/planisphere-wrap/capture"&&r.status()===200),
   page.locator("button[type=submit]").click()
  ]);await wait();
 };
 const actual=async()=>await page.locator("#observations li button").allTextContents();
 const text=(s)=>page.locator(s).textContent();
 await wait();
 expect.equal(await text("#count"),"0","new journal");
 await submit("L","340 2 200");await submit("M","0 90 180 270 0");await submit("L","0 90 180 270 0");
 expect.equal(JSON.stringify(await actual()),JSON.stringify(["001 / L / -140 degrees", "002 / M / 360 degrees", "003 / L / 360 degrees"]),"domain readings in server order");
 expect.equal(await text("#measure"),"1000","intake-ticket statistic");
 await page.getByRole("button",{name:"001 / L / -140 degrees",exact:true}).click();
 expect.equal(await text("#detail"),"340 2 200","selected raw data, not a recalculation");
 await page.locator("#label").fill("L");await page.locator("#source").fill("340 2 200");
 await Promise.all([
  page.waitForResponse(r=>new URL(r.url()).pathname==="/desk/planisphere-wrap/tsv-summary"&&r.status()===200),
  page.locator("#command").click()
 ]);await wait();
 expect.equal(await text("#version"),"3","command revision");
 expect.equal(await text("#note"),"L\t-140\nL\t360\nM\t360","command feedback");
 expect.equal(JSON.stringify(await actual()),JSON.stringify(["001 / L / -140 degrees", "002 / M / 360 degrees", "003 / L / 360 degrees"]),"command rows");
 await page.reload();await wait();
 expect.equal(await text("#version"),"3","state persists on reload");
 expect.equal(await text("#count"),"3","server count after reload");
 expect.equal(await text("#note"),"","ephemeral command feedback cleared");

 const inspections=[{"source": "-10 170", "v": 180, "expect": "170 deg"}, {"source": "340 2 200", "v": -140, "expect": "200 deg"}];
 for(const [index,entry] of inspections.entries()){
   await submit("inspection-"+index,entry.source);
   expect.equal(await text("#annotation"),entry.expect,"domain projection of selected ticket");
 }
 const last=inspections.at(-1), previous=inspections[0];
 await page.locator("#inspect-previous").click();expect.equal(await text("#annotation"),previous.expect,"previous intake ticket");await page.locator("#inspect-next").click();expect.equal(await text("#annotation"),last.expect,"returned to latest ticket");expect.ok(await page.locator("#inspect-next").isDisabled(),"end clamps navigation");

 expect.ok(await page.locator("#source").isVisible() && await page.locator("#measure").isVisible(),"responsive journal controls");
}
