export async function run(page,{expect,viewport}){
 const wait=async()=>{
  await page.waitForFunction(()=>document.querySelector("#message")?.textContent==="Ready"&&!document.querySelector("#editor").hasAttribute("aria-busy"));
 };
 const submit=async(label,raw)=>{
  await page.locator("#label").fill(label);
  await page.locator("#source").fill(raw);
  await Promise.all([
   page.waitForResponse(r=>new URL(r.url()).pathname==="/desk/lens-stripe/capture"&&r.status()===200),
   page.locator("button[type=submit]").click()
  ]);await wait();
 };
 const actual=async()=>await page.locator("#observations li button").allTextContents();
 const text=(s)=>page.locator(s).textContent();
 await wait();
 expect.equal(await text("#count"),"0","new journal");
 await submit("L","4 1 2 0 1 2");await submit("M","2 6 0 0 1 2 3 5 6");await submit("L","2 6 0 0 1 2 3 5 6");
 expect.equal(JSON.stringify(await actual()),JSON.stringify(["001 / L / 0 pixels", "002 / M / 4 pixels", "003 / L / 4 pixels"]),"domain readings in server order");
 expect.equal(await text("#measure"),"3","intake-ticket statistic");
 await page.getByRole("button",{name:"001 / L / 0 pixels",exact:true}).click();
 expect.equal(await text("#detail"),"4 1 2 0 1 2","selected raw data, not a recalculation");
 await page.locator("#label").fill("L");await page.locator("#source").fill("4 1 2 0 1 2");
 await Promise.all([
  page.waitForResponse(r=>new URL(r.url()).pathname==="/desk/lens-stripe/local-rewind"&&r.status()===200),
  page.locator("#command").click()
 ]);await wait();
 expect.equal(await text("#version"),"4","command revision");
 expect.equal(await text("#note"),"","command feedback");
 expect.equal(JSON.stringify(await actual()),JSON.stringify(["001 / L / 0 pixels", "002 / M / 4 pixels"]),"command rows");
 await page.reload();await wait();
 expect.equal(await text("#version"),"4","state persists on reload");
 expect.equal(await text("#count"),"2","server count after reload");
 expect.equal(await text("#note"),"","ephemeral command feedback cleared");

 const inspections=[{"source": "3 5 1 1 2 3 6 7", "v": 3, "expect": "phase 1: 3/5"}, {"source": "2 6 0 0 1 2 3 5 6", "v": 4, "expect": "phase 0: 4/6"}];
 for(const [index,entry] of inspections.entries()){
   await submit("inspection-"+index,entry.source);
   expect.equal(await text("#annotation"),entry.expect,"domain projection of selected ticket");
 }
 const last=inspections.at(-1), previous=inspections[0];
 await page.locator("#compare-first").click();expect.ok((await text("#comparison")).length>0,"comparison opened");expect.equal(await text("#annotation"),last.expect,"comparison did not move selection");await page.locator("#compare-first").click();expect.equal(await text("#comparison"),"","comparison removed");

 expect.ok(await page.locator("#source").isVisible() && await page.locator("#measure").isVisible(),"responsive journal controls");
}
