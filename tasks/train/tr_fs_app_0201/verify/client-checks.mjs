export async function run(page,{expect,viewport}){
 const wait=async()=>{
  await page.waitForFunction(()=>document.querySelector("#message")?.textContent==="Ready"&&!document.querySelector("#editor").hasAttribute("aria-busy"));
 };
 const submit=async(label,raw)=>{
  await page.locator("#label").fill(label);
  await page.locator("#source").fill(raw);
  await Promise.all([
   page.waitForResponse(r=>new URL(r.url()).pathname==="/desk/mirror-sort/capture"&&r.status()===200),
   page.locator("button[type=submit]").click()
  ]);await wait();
 };
 const actual=async()=>await page.locator("#observations li button").allTextContents();
 const text=(s)=>page.locator(s).textContent();
 await wait();
 expect.equal(await text("#count"),"0","new journal");
 await submit("L","bd/bd");await submit("M","bb/bd");await submit("L","bb/bd");
 expect.equal(JSON.stringify(await actual()),JSON.stringify(["001 / L / 0 mismatches", "002 / M / 1 mismatches", "003 / L / 1 mismatches"]),"domain readings in server order");
 expect.equal(await text("#measure"),"0","intake-ticket statistic");
 await page.getByRole("button",{name:"001 / L / 0 mismatches",exact:true}).click();
 expect.equal(await text("#detail"),"bd/bd","selected raw data, not a recalculation");
 await page.locator("#label").fill("L");await page.locator("#source").fill("bd/bd");
 await Promise.all([
  page.waitForResponse(r=>new URL(r.url()).pathname==="/desk/mirror-sort/two-per-lane"&&r.status()===200),
  page.locator("#command").click()
 ]);await wait();
 expect.equal(await text("#version"),"4","command revision");
 expect.equal(await text("#note"),"","command feedback");
 expect.equal(JSON.stringify(await actual()),JSON.stringify(["002 / M / 1 mismatches", "003 / L / 1 mismatches"]),"command rows");
 await page.reload();await wait();
 expect.equal(await text("#version"),"4","state persists on reload");
 expect.equal(await text("#count"),"2","server count after reload");
 expect.equal(await text("#note"),"","ephemeral command feedback cleared");

 const inspections=[{"source": "bp/qd", "v": 0, "expect": "qd / 0"}, {"source": "ox/x", "v": 1, "expect": "xo / 1"}];
 for(const [index,entry] of inspections.entries()){
   await submit("inspection-"+index,entry.source);
   expect.equal(await text("#annotation"),entry.expect,"domain projection of selected ticket");
 }
 const last=inspections.at(-1), previous=inspections[0];
 await page.locator("#compare-first").click();expect.ok((await text("#comparison")).length>0,"comparison opened");expect.equal(await text("#annotation"),last.expect,"comparison did not move selection");await page.locator("#compare-first").click();expect.equal(await text("#comparison"),"","comparison removed");

 expect.ok(await page.locator("#source").isVisible() && await page.locator("#measure").isVisible(),"responsive journal controls");
}
