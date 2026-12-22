export async function run(page,{expect,viewport}){
 const wait=async()=>{
  await page.waitForFunction(()=>document.querySelector("#message")?.textContent==="Ready"&&!document.querySelector("#editor").hasAttribute("aria-busy"));
 };
 const submit=async(label,raw)=>{
  await page.locator("#label").fill(label);
  await page.locator("#source").fill(raw);
  await Promise.all([
   page.waitForResponse(r=>new URL(r.url()).pathname==="/desk/diagonal-coeff/capture"&&r.status()===200),
   page.locator("button[type=submit]").click()
  ]);await wait();
 };
 const actual=async()=>await page.locator("#observations li button").allTextContents();
 const text=(s)=>page.locator(s).textContent();
 await wait();
 expect.equal(await text("#count"),"0","new journal");
 await submit("L","4 4 0");await submit("M","4 2 2");await submit("L","4 2 2");
 expect.equal(JSON.stringify(await actual()),JSON.stringify(["001 / L / -1 index", "002 / M / 11 index", "003 / L / 11 index"]),"domain readings in server order");
 expect.equal(await text("#measure"),"12","intake-ticket statistic");
 await page.getByRole("button",{name:"001 / L / -1 index",exact:true}).click();
 expect.equal(await text("#detail"),"4 4 0","selected raw data, not a recalculation");
 await page.locator("#label").fill("L");await page.locator("#source").fill("4 4 0");
 await Promise.all([
  page.waitForResponse(r=>new URL(r.url()).pathname==="/desk/diagonal-coeff/inverted-table"&&r.status()===200),
  page.locator("#command").click()
 ]);await wait();
 expect.equal(await text("#version"),"3","command revision");
 expect.equal(await text("#note"),"","command feedback");
 expect.equal(JSON.stringify(await actual()),JSON.stringify(["002 / M / 11 index", "003 / L / 11 index", "001 / L / -1 index"]),"command rows");
 await page.reload();await wait();
 expect.equal(await text("#version"),"3","state persists on reload");
 expect.equal(await text("#count"),"3","server count after reload");
 expect.equal(await text("#note"),"","ephemeral command feedback cleared");

 const inspections=[{"source": "4 2 2", "v": 11, "expect": "AC#11"}, {"source": "4 4 0", "v": -1, "expect": "Outside"}];
 for(const [index,entry] of inspections.entries()){
   await submit("inspection-"+index,entry.source);
   expect.equal(await text("#annotation"),entry.expect,"domain projection of selected ticket");
 }
 const last=inspections.at(-1), previous=inspections[0];
 const select=page.locator("#inspector-ticket");const options=await select.locator("option").allTextContents();const prev=options.find(t=>t.endsWith(" / inspection-0")).split(" / ")[0];await select.selectOption(prev);expect.equal(await text("#annotation"),previous.expect,"select and journal share selection");expect.equal(await page.locator('[data-ticket="'+prev+'"]').getAttribute("aria-pressed"),"true","selected button follows the selector");

 expect.ok(await page.locator("#source").isVisible() && await page.locator("#measure").isVisible(),"responsive journal controls");
}
