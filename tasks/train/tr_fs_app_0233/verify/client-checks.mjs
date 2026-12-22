export async function run(page,{expect,viewport}){
 const wait=async()=>{
  await page.waitForFunction(()=>document.querySelector("#message")?.textContent==="Ready"&&!document.querySelector("#editor").hasAttribute("aria-busy"));
 };
 const submit=async(label,raw)=>{
  await page.locator("#label").fill(label);
  await page.locator("#source").fill(raw);
  await Promise.all([
   page.waitForResponse(r=>new URL(r.url()).pathname==="/desk/rubric-numerals/capture"&&r.status()===200),
   page.locator("button[type=submit]").click()
  ]);await wait();
 };
 const actual=async()=>await page.locator("#observations li button").allTextContents();
 const text=(s)=>page.locator(s).textContent();
 await wait();
 expect.equal(await text("#count"),"0","new journal");
 await submit("L","VI");await submit("M","MCMXCIX");await submit("L","MCMXCIX");
 expect.equal(JSON.stringify(await actual()),JSON.stringify(["001 / L / 0 letters", "002 / M / 9 letters", "003 / L / 9 letters"]),"domain readings in server order");
 expect.equal(await text("#measure"),"18","intake-ticket statistic");
 await page.getByRole("button",{name:"001 / L / 0 letters",exact:true}).click();
 expect.equal(await text("#detail"),"VI","selected raw data, not a recalculation");
 await page.locator("#label").fill("L");await page.locator("#source").fill("VI");
 await Promise.all([
  page.waitForResponse(r=>new URL(r.url()).pathname==="/desk/rubric-numerals/local-rewind"&&r.status()===200),
  page.locator("#command").click()
 ]);await wait();
 expect.equal(await text("#version"),"4","command revision");
 expect.equal(await text("#note"),"","command feedback");
 expect.equal(JSON.stringify(await actual()),JSON.stringify(["001 / L / 0 letters", "002 / M / 9 letters"]),"command rows");
 await page.reload();await wait();
 expect.equal(await text("#version"),"4","state persists on reload");
 expect.equal(await text("#count"),"2","server count after reload");
 expect.equal(await text("#note"),"","ephemeral command feedback cleared");

 const inspections=[{"source": "MCMXCIX", "v": 9, "expect": "MDCCCCLXXXXVIIII"}, {"source": "VI", "v": 0, "expect": "VI"}];
 for(const [index,entry] of inspections.entries()){
   await submit("inspection-"+index,entry.source);
   expect.equal(await text("#annotation"),entry.expect,"domain projection of selected ticket");
 }
 const last=inspections.at(-1), previous=inspections[0];
 const select=page.locator("#inspector-ticket");const options=await select.locator("option").allTextContents();const prev=options.find(t=>t.endsWith(" / inspection-0")).split(" / ")[0];await select.selectOption(prev);expect.equal(await text("#annotation"),previous.expect,"select and journal share selection");expect.equal(await page.locator('[data-ticket="'+prev+'"]').getAttribute("aria-pressed"),"true","selected button follows the selector");

 expect.ok(await page.locator("#source").isVisible() && await page.locator("#measure").isVisible(),"responsive journal controls");
}
