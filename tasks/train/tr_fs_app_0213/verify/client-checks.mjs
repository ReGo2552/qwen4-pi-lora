export async function run(page,{expect,viewport}){
 const wait=async()=>{
  await page.waitForFunction(()=>document.querySelector("#message")?.textContent==="Ready"&&!document.querySelector("#editor").hasAttribute("aria-busy"));
 };
 const submit=async(label,raw)=>{
  await page.locator("#label").fill(label);
  await page.locator("#source").fill(raw);
  await Promise.all([
   page.waitForResponse(r=>new URL(r.url()).pathname==="/desk/bridge-nulling/capture"&&r.status()===200),
   page.locator("button[type=submit]").click()
  ]);await wait();
 };
 const actual=async()=>await page.locator("#observations li button").allTextContents();
 const text=(s)=>page.locator(s).textContent();
 await wait();
 expect.equal(await text("#count"),"0","new journal");
 await submit("L","2 2 2");await submit("M","-2 -1 0");await submit("L","-2 -1 0");
 expect.equal(JSON.stringify(await actual()),JSON.stringify(["001 / L / -1 tenths", "002 / M / 20 tenths", "003 / L / 20 tenths"]),"domain readings in server order");
 expect.equal(await text("#measure"),"1","intake-ticket statistic");
 await page.getByRole("button",{name:"001 / L / -1 tenths",exact:true}).click();
 expect.equal(await text("#detail"),"2 2 2","selected raw data, not a recalculation");
 await page.locator("#label").fill("L");await page.locator("#source").fill("2 2 2");
 await Promise.all([
  page.waitForResponse(r=>new URL(r.url()).pathname==="/desk/bridge-nulling/paired-offset"&&r.status()===200),
  page.locator("#command").click()
 ]);await wait();
 expect.equal(await text("#version"),"3","command revision");
 expect.equal(await text("#note"),"21","command feedback");
 expect.equal(JSON.stringify(await actual()),JSON.stringify(["001 / L / -1 tenths", "002 / M / 20 tenths", "003 / L / 20 tenths"]),"command rows");
 await page.reload();await wait();
 expect.equal(await text("#version"),"3","state persists on reload");
 expect.equal(await text("#count"),"3","server count after reload");
 expect.equal(await text("#note"),"","ephemeral command feedback cleared");

 const inspections=[{"source": "2 -1", "v": 7, "expect": "tap 0 + 7/10"}, {"source": "2 2 2", "v": -1, "expect": "No balance"}];
 for(const [index,entry] of inspections.entries()){
   await submit("inspection-"+index,entry.source);
   expect.equal(await text("#annotation"),entry.expect,"domain projection of selected ticket");
 }
 const last=inspections.at(-1), previous=inspections[0];
 const select=page.locator("#inspector-ticket");const options=await select.locator("option").allTextContents();const prev=options.find(t=>t.endsWith(" / inspection-0")).split(" / ")[0];await select.selectOption(prev);expect.equal(await text("#annotation"),previous.expect,"select and journal share selection");expect.equal(await page.locator('[data-ticket="'+prev+'"]').getAttribute("aria-pressed"),"true","selected button follows the selector");

 expect.ok(await page.locator("#source").isVisible() && await page.locator("#measure").isVisible(),"responsive journal controls");
}
