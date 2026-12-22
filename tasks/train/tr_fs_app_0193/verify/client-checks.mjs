export async function run(page,{expect,viewport}){
 const wait=async()=>{
  await page.waitForFunction(()=>document.querySelector("#message")?.textContent==="Ready"&&!document.querySelector("#editor").hasAttribute("aria-busy"));
 };
 const submit=async(label,raw)=>{
  await page.locator("#label").fill(label);
  await page.locator("#source").fill(raw);
  await Promise.all([
   page.waitForResponse(r=>new URL(r.url()).pathname==="/desk/alias-fold/capture"&&r.status()===200),
   page.locator("button[type=submit]").click()
  ]);await wait();
 };
 const actual=async()=>await page.locator("#observations li button").allTextContents();
 const text=(s)=>page.locator(s).textContent();
 await wait();
 expect.equal(await text("#count"),"0","new journal");
 await submit("L","5");await submit("M","8 0 4 12");await submit("L","8 0 4 12");
 expect.equal(JSON.stringify(await actual()),JSON.stringify(["001 / L / 8 hertz", "002 / M / 8 hertz"]),"domain readings in server order");
 expect.equal(await text("#measure"),"2","intake-ticket statistic");
 await page.getByRole("button",{name:"001 / L / 8 hertz",exact:true}).click();
 expect.equal(await text("#detail"),"8 0 4 12","selected raw data, not a recalculation");
 await page.locator("#label").fill("L");await page.locator("#source").fill("5");
 await Promise.all([
  page.waitForResponse(r=>new URL(r.url()).pathname==="/desk/alias-fold/personal-best"&&r.status()===200),
  page.locator("#command").click()
 ]);await wait();
 expect.equal(await text("#version"),"4","command revision");
 expect.equal(await text("#note"),"","command feedback");
 expect.equal(JSON.stringify(await actual()),JSON.stringify(["002 / M / 8 hertz"]),"command rows");
 await page.reload();await wait();
 expect.equal(await text("#version"),"4","state persists on reload");
 expect.equal(await text("#count"),"1","server count after reload");
 expect.equal(await text("#note"),"","ephemeral command feedback cleared");

 const inspections=[{"source": "10 -1 14 29", "v": 6, "expect": "1/4/1=6"}, {"source": "8 0 4 12", "v": 8, "expect": "0/4/4=8"}];
 for(const [index,entry] of inspections.entries()){
   await submit("inspection-"+index,entry.source);
   expect.equal(await text("#annotation"),entry.expect,"domain projection of selected ticket");
 }
 const last=inspections.at(-1), previous=inspections[0];
 const select=page.locator("#inspector-ticket");const options=await select.locator("option").allTextContents();const prev=options.find(t=>t.endsWith(" / inspection-0")).split(" / ")[0];await select.selectOption(prev);expect.equal(await text("#annotation"),previous.expect,"select and journal share selection");expect.equal(await page.locator('[data-ticket="'+prev+'"]').getAttribute("aria-pressed"),"true","selected button follows the selector");

 expect.ok(await page.locator("#source").isVisible() && await page.locator("#measure").isVisible(),"responsive journal controls");
}
