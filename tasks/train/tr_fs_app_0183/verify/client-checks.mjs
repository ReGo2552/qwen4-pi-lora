export async function run(page,{expect,viewport}){
 const wait=async()=>{
  await page.waitForFunction(()=>document.querySelector("#message")?.textContent==="Ready"&&!document.querySelector("#editor").hasAttribute("aria-busy"));
 };
 const submit=async(label,raw)=>{
  await page.locator("#label").fill(label);
  await page.locator("#source").fill(raw);
  await Promise.all([
   page.waitForResponse(r=>new URL(r.url()).pathname==="/desk/seeing-width/capture"&&r.status()===200),
   page.locator("button[type=submit]").click()
  ]);await wait();
 };
 const actual=async()=>await page.locator("#observations li button").allTextContents();
 const text=(s)=>page.locator(s).textContent();
 await wait();
 expect.equal(await text("#count"),"0","new journal");
 await submit("L","8 8 8");await submit("M","2 5 6 5 2");await submit("L","2 5 6 5 2");
 expect.equal(JSON.stringify(await actual()),JSON.stringify(["001 / L / 0 pixels", "002 / M / 3 pixels", "003 / L / 3 pixels"]),"domain readings in server order");
 expect.equal(await text("#measure"),"3","intake-ticket statistic");
 await page.getByRole("button",{name:"001 / L / 0 pixels",exact:true}).click();
 expect.equal(await text("#detail"),"8 8 8","selected raw data, not a recalculation");
 await page.locator("#label").fill("L");await page.locator("#source").fill("8 8 8");
 await Promise.all([
  page.waitForResponse(r=>new URL(r.url()).pathname==="/desk/seeing-width/stamp-copy"&&r.status()===200),
  page.locator("#command").click()
 ]);await wait();
 expect.equal(await text("#version"),"4","command revision");
 expect.equal(await text("#note"),"","command feedback");
 expect.equal(JSON.stringify(await actual()),JSON.stringify(["001 / L / 0 pixels", "002 / M / 3 pixels", "003 / L / 3 pixels", "004 / L / 3 pixels"]),"command rows");
 await page.reload();await wait();
 expect.equal(await text("#version"),"4","state persists on reload");
 expect.equal(await text("#count"),"4","server count after reload");
 expect.equal(await text("#note"),"","ephemeral command feedback cleared");

 const inspections=[{"source": "0 10 5 0 8 0", "v": 2, "expect": "1..2"}, {"source": "8 8 8", "v": 0, "expect": "Flat"}];
 for(const [index,entry] of inspections.entries()){
   await submit("inspection-"+index,entry.source);
   expect.equal(await text("#annotation"),entry.expect,"domain projection of selected ticket");
 }
 const last=inspections.at(-1), previous=inspections[0];
 const select=page.locator("#inspector-ticket");const options=await select.locator("option").allTextContents();const prev=options.find(t=>t.endsWith(" / inspection-0")).split(" / ")[0];await select.selectOption(prev);expect.equal(await text("#annotation"),previous.expect,"select and journal share selection");expect.equal(await page.locator('[data-ticket="'+prev+'"]').getAttribute("aria-pressed"),"true","selected button follows the selector");

 expect.ok(await page.locator("#source").isVisible() && await page.locator("#measure").isVisible(),"responsive journal controls");
}
