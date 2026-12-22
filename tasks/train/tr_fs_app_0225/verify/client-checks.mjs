export async function run(page,{expect,viewport}){
 const wait=async()=>{
  await page.waitForFunction(()=>document.querySelector("#message")?.textContent==="Ready"&&!document.querySelector("#editor").hasAttribute("aria-busy"));
 };
 const submit=async(label,raw)=>{
  await page.locator("#label").fill(label);
  await page.locator("#source").fill(raw);
  await Promise.all([
   page.waitForResponse(r=>new URL(r.url()).pathname==="/desk/overlap-windows/capture"&&r.status()===200),
   page.locator("button[type=submit]").click()
  ]);await wait();
 };
 const actual=async()=>await page.locator("#observations li button").allTextContents();
 const text=(s)=>page.locator(s).textContent();
 await wait();
 expect.equal(await text("#count"),"0","new journal");
 await submit("L","2 / 1 2 1 2 / 2 1 2 1");await submit("M","2 / 4 1 / 0 7");await submit("L","2 / 4 1 / 0 7");
 expect.equal(JSON.stringify(await actual()),JSON.stringify(["001 / L / 0 ripple", "002 / M / 7 ripple", "003 / L / 7 ripple"]),"domain readings in server order");
 expect.equal(await text("#measure"),"0","intake-ticket statistic");
 await page.getByRole("button",{name:"001 / L / 0 ripple",exact:true}).click();
 expect.equal(await text("#detail"),"2 / 1 2 1 2 / 2 1 2 1","selected raw data, not a recalculation");
 await page.locator("#label").fill("L");await page.locator("#source").fill("2 / 1 2 1 2 / 2 1 2 1");
 await Promise.all([
  page.waitForResponse(r=>new URL(r.url()).pathname==="/desk/overlap-windows/two-per-lane"&&r.status()===200),
  page.locator("#command").click()
 ]);await wait();
 expect.equal(await text("#version"),"4","command revision");
 expect.equal(await text("#note"),"","command feedback");
 expect.equal(JSON.stringify(await actual()),JSON.stringify(["002 / M / 7 ripple", "003 / L / 7 ripple"]),"command rows");
 await page.reload();await wait();
 expect.equal(await text("#version"),"4","state persists on reload");
 expect.equal(await text("#count"),"2","server count after reload");
 expect.equal(await text("#note"),"","ephemeral command feedback cleared");

 const inspections=[{"source": "2 / 4 1 / 0 7", "v": 7, "expect": "phase 0 / ripple 7"}, {"source": "3 / 1 2 / 2 3", "v": 6, "expect": "phase 2 / ripple 6"}];
 for(const [index,entry] of inspections.entries()){
   await submit("inspection-"+index,entry.source);
   expect.equal(await text("#annotation"),entry.expect,"domain projection of selected ticket");
 }
 const last=inspections.at(-1), previous=inspections[0];
 const before=await text("#version");await page.locator("#source").fill("scratch");await page.locator("#label").fill("different");await page.locator("#copy-to-form").click();expect.equal(await page.locator("#source").inputValue(),last.source,"load selected source");expect.equal(await page.locator("#label").inputValue(),"inspection-1","load selected label");expect.equal(await text("#version"),before,"copy did not commit");

 expect.ok(await page.locator("#source").isVisible() && await page.locator("#measure").isVisible(),"responsive journal controls");
}
