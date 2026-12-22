export async function run(page,{expect,viewport}){
 const wait=async()=>{
  await page.waitForFunction(()=>document.querySelector("#message")?.textContent==="Ready"&&!document.querySelector("#editor").hasAttribute("aria-busy"));
 };
 const submit=async(label,raw)=>{
  await page.locator("#label").fill(label);
  await page.locator("#source").fill(raw);
  await Promise.all([
   page.waitForResponse(r=>new URL(r.url()).pathname==="/desk/patch-normal/capture"&&r.status()===200),
   page.locator("button[type=submit]").click()
  ]);await wait();
 };
 const actual=async()=>await page.locator("#observations li button").allTextContents();
 const text=(s)=>page.locator(s).textContent();
 await wait();
 expect.equal(await text("#count"),"0","new journal");
 await submit("L","2 5 9 out1:0");await submit("M","2 5 9 out1:0 in1:2");await submit("L","2 5 9 out1:0 in1:2");
 expect.equal(JSON.stringify(await actual()),JSON.stringify(["001 / L / 5 level", "002 / M / 9 level", "003 / L / 9 level"]),"domain readings in server order");
 expect.equal(await text("#measure"),"0","intake-ticket statistic");
 await page.getByRole("button",{name:"001 / L / 5 level",exact:true}).click();
 expect.equal(await text("#detail"),"2 5 9 out1:0","selected raw data, not a recalculation");
 await page.locator("#label").fill("L");await page.locator("#source").fill("2 5 9 out1:0");
 await Promise.all([
  page.waitForResponse(r=>new URL(r.url()).pathname==="/desk/patch-normal/seal"&&r.status()===200),
  page.locator("#command").click()
 ]);await wait();
 expect.equal(await text("#version"),"4","command revision");
 expect.equal(await text("#note"),"sealed","command feedback");
 expect.equal(JSON.stringify(await actual()),JSON.stringify(["001 / L / 5 level", "002 / M / 9 level", "003 / L / 9 level"]),"command rows");
 await page.reload();await wait();
 expect.equal(await text("#version"),"4","state persists on reload");
 expect.equal(await text("#count"),"3","server count after reload");
 expect.equal(await text("#note"),"","ephemeral command feedback cleared");

 const inspections=[{"source": "2 5 9 out1:0 in1:2", "v": 9, "expect": "C=9"}, {"source": "2 5 9 out1:0", "v": 5, "expect": "B=5"}];
 for(const [index,entry] of inspections.entries()){
   await submit("inspection-"+index,entry.source);
   expect.equal(await text("#annotation"),entry.expect,"domain projection of selected ticket");
 }
 const last=inspections.at(-1), previous=inspections[0];
 const select=page.locator("#inspector-ticket");const options=await select.locator("option").allTextContents();const prev=options.find(t=>t.endsWith(" / inspection-0")).split(" / ")[0];await select.selectOption(prev);expect.equal(await text("#annotation"),previous.expect,"select and journal share selection");expect.equal(await page.locator('[data-ticket="'+prev+'"]').getAttribute("aria-pressed"),"true","selected button follows the selector");

 expect.ok(await page.locator("#source").isVisible() && await page.locator("#measure").isVisible(),"responsive journal controls");
}
