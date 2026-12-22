export async function run(page,{expect,viewport}){
 const wait=async()=>{
  await page.waitForFunction(()=>document.querySelector("#message")?.textContent==="Ready"&&!document.querySelector("#editor").hasAttribute("aria-busy"));
 };
 const submit=async(label,raw)=>{
  await page.locator("#label").fill(label);
  await page.locator("#source").fill(raw);
  await Promise.all([
   page.waitForResponse(r=>new URL(r.url()).pathname==="/desk/photo-raters/capture"&&r.status()===200),
   page.locator("button[type=submit]").click()
  ]);await wait();
 };
 const actual=async()=>await page.locator("#observations li button").allTextContents();
 const text=(s)=>page.locator(s).textContent();
 await wait();
 expect.equal(await text("#count"),"0","new journal");
 await submit("L","01 01 10 10");await submit("M","00 11");await submit("L","00 11");
 expect.equal(JSON.stringify(await actual()),JSON.stringify(["001 / L / -1000 permille", "002 / M / 1000 permille", "003 / L / 1000 permille"]),"domain readings in server order");
 expect.equal(await text("#measure"),"2000","intake-ticket statistic");
 await page.getByRole("button",{name:"001 / L / -1000 permille",exact:true}).click();
 expect.equal(await text("#detail"),"01 01 10 10","selected raw data, not a recalculation");
 await page.locator("#label").fill("L");await page.locator("#source").fill("01 01 10 10");
 await Promise.all([
  page.waitForResponse(r=>new URL(r.url()).pathname==="/desk/photo-raters/seal"&&r.status()===200),
  page.locator("#command").click()
 ]);await wait();
 expect.equal(await text("#version"),"4","command revision");
 expect.equal(await text("#note"),"sealed","command feedback");
 expect.equal(JSON.stringify(await actual()),JSON.stringify(["001 / L / -1000 permille", "002 / M / 1000 permille", "003 / L / 1000 permille"]),"command rows");
 await page.reload();await wait();
 expect.equal(await text("#version"),"4","state persists on reload");
 expect.equal(await text("#count"),"3","server count after reload");
 expect.equal(await text("#note"),"","ephemeral command feedback cleared");

 const inspections=[{"source": "00 00 01 11 11", "v": 615, "expect": "4/5 agree; 615 permille"}, {"source": "11 11", "v": 0, "expect": "2/2 agree; 0 permille"}];
 for(const [index,entry] of inspections.entries()){
   await submit("inspection-"+index,entry.source);
   expect.equal(await text("#annotation"),entry.expect,"domain projection of selected ticket");
 }
 const last=inspections.at(-1), previous=inspections[0];
 await page.locator("#compare-first").click();expect.ok((await text("#comparison")).length>0,"comparison opened");expect.equal(await text("#annotation"),last.expect,"comparison did not move selection");await page.locator("#compare-first").click();expect.equal(await text("#comparison"),"","comparison removed");

 expect.ok(await page.locator("#source").isVisible() && await page.locator("#measure").isVisible(),"responsive journal controls");
}
