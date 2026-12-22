export async function run(page,{expect,viewport}){
 const wait=async()=>{
  await page.waitForFunction(()=>document.querySelector("#message")?.textContent==="Ready"&&!document.querySelector("#editor").hasAttribute("aria-busy"));
 };
 const submit=async(label,raw)=>{
  await page.locator("#label").fill(label);
  await page.locator("#source").fill(raw);
  await Promise.all([
   page.waitForResponse(r=>new URL(r.url()).pathname==="/desk/meridian-catalog/capture"&&r.status()===200),
   page.locator("button[type=submit]").click()
  ]);await wait();
 };
 const actual=async()=>await page.locator("#observations li button").allTextContents();
 const text=(s)=>page.locator(s).textContent();
 await wait();
 expect.equal(await text("#count"),"0","new journal");
 await submit("L","1 2 24 1");await submit("M","5 10 5 10");await submit("L","5 10 5 10");
 expect.equal(JSON.stringify(await actual()),JSON.stringify(["001 / L / -1 minutes", "002 / M / 1440 minutes", "003 / L / 1440 minutes"]),"domain readings in server order");
 expect.equal(await text("#measure"),"-1","intake-ticket statistic");
 await page.getByRole("button",{name:"001 / L / -1 minutes",exact:true}).click();
 expect.equal(await text("#detail"),"1 2 24 1","selected raw data, not a recalculation");
 await page.locator("#label").fill("L");await page.locator("#source").fill("1 2 24 1");
 await Promise.all([
  page.waitForResponse(r=>new URL(r.url()).pathname==="/desk/meridian-catalog/watch"&&r.status()===200),
  page.locator("#command").click()
 ]);await wait();
 expect.equal(await text("#version"),"3","command revision");
 expect.equal(await text("#note"),"3","command feedback");
 expect.equal(JSON.stringify(await actual()),JSON.stringify(["001 / L / -1 minutes", "002 / M / 1440 minutes", "003 / L / 1440 minutes"]),"command rows");
 await page.reload();await wait();
 expect.equal(await text("#version"),"3","state persists on reload");
 expect.equal(await text("#count"),"3","server count after reload");
 expect.equal(await text("#note"),"","ephemeral command feedback cleared");

 const inspections=[{"source": "23 50 0 5 1 0", "v": 15, "expect": "00:05"}, {"source": "1 2 24 1", "v": -1, "expect": "No transit"}];
 for(const [index,entry] of inspections.entries()){
   await submit("inspection-"+index,entry.source);
   expect.equal(await text("#annotation"),entry.expect,"domain projection of selected ticket");
 }
 const last=inspections.at(-1), previous=inspections[0];
 await page.locator("#compare-first").click();expect.ok((await text("#comparison")).length>0,"comparison opened");expect.equal(await text("#annotation"),last.expect,"comparison did not move selection");await page.locator("#compare-first").click();expect.equal(await text("#comparison"),"","comparison removed");

 expect.ok(await page.locator("#source").isVisible() && await page.locator("#measure").isVisible(),"responsive journal controls");
}
