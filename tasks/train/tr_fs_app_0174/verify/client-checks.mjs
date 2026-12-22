export async function run(page,{expect,viewport}){
 const wait=async()=>{
  await page.waitForFunction(()=>document.querySelector("#message")?.textContent==="Ready"&&!document.querySelector("#editor").hasAttribute("aria-busy"));
 };
 const submit=async(label,raw)=>{
  await page.locator("#label").fill(label);
  await page.locator("#source").fill(raw);
  await Promise.all([
   page.waitForResponse(r=>new URL(r.url()).pathname==="/desk/shadow-stairs/capture"&&r.status()===200),
   page.locator("button[type=submit]").click()
  ]);await wait();
 };
 const actual=async()=>await page.locator("#observations li button").allTextContents();
 const text=(s)=>page.locator(s).textContent();
 await wait();
 expect.equal(await text("#count"),"0","new journal");
 await submit("L","3 3 3");await submit("M","6 0 7 0");await submit("L","6 0 7 0");
 expect.equal(JSON.stringify(await actual()),JSON.stringify(["001 / L / 0 cells", "002 / M / 11 cells", "003 / L / 11 cells"]),"domain readings in server order");
 expect.equal(await text("#measure"),"1","intake-ticket statistic");
 await page.getByRole("button",{name:"001 / L / 0 cells",exact:true}).click();
 expect.equal(await text("#detail"),"3 3 3","selected raw data, not a recalculation");
 await page.locator("#label").fill("L");await page.locator("#source").fill("3 3 3");
 await Promise.all([
  page.waitForResponse(r=>new URL(r.url()).pathname==="/desk/shadow-stairs/watch"&&r.status()===200),
  page.locator("#command").click()
 ]);await wait();
 expect.equal(await text("#version"),"3","command revision");
 expect.equal(await text("#note"),"3","command feedback");
 expect.equal(JSON.stringify(await actual()),JSON.stringify(["001 / L / 0 cells", "002 / M / 11 cells", "003 / L / 11 cells"]),"command rows");
 await page.reload();await wait();
 expect.equal(await text("#version"),"3","state persists on reload");
 expect.equal(await text("#count"),"3","server count after reload");
 expect.equal(await text("#note"),"","ephemeral command feedback cleared");

 const inspections=[{"source": "4 0 0 0", "v": 6, "expect": "10 total cells"}, {"source": "3 3 3", "v": 0, "expect": "9 total cells"}];
 for(const [index,entry] of inspections.entries()){
   await submit("inspection-"+index,entry.source);
   expect.equal(await text("#annotation"),entry.expect,"domain projection of selected ticket");
 }
 const last=inspections.at(-1), previous=inspections[0];
 await page.locator("#inspect-previous").click();expect.equal(await text("#annotation"),previous.expect,"previous intake ticket");await page.locator("#inspect-next").click();expect.equal(await text("#annotation"),last.expect,"returned to latest ticket");expect.ok(await page.locator("#inspect-next").isDisabled(),"end clamps navigation");

 expect.ok(await page.locator("#source").isVisible() && await page.locator("#measure").isVisible(),"responsive journal controls");
}
