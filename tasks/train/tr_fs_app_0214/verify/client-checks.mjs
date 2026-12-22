export async function run(page,{expect,viewport}){
 const wait=async()=>{
  await page.waitForFunction(()=>document.querySelector("#message")?.textContent==="Ready"&&!document.querySelector("#editor").hasAttribute("aria-busy"));
 };
 const submit=async(label,raw)=>{
  await page.locator("#label").fill(label);
  await page.locator("#source").fill(raw);
  await Promise.all([
   page.waitForResponse(r=>new URL(r.url()).pathname==="/desk/weighing-hypotheses/capture"&&r.status()===200),
   page.locator("button[type=submit]").click()
  ]);await wait();
 };
 const actual=async()=>await page.locator("#observations li button").allTextContents();
 const text=(s)=>page.locator(s).textContent();
 await wait();
 expect.equal(await text("#count"),"0","new journal");
 await submit("L","ABC A:B:> A:B:<");await submit("M","ABC");await submit("L","ABC");
 expect.equal(JSON.stringify(await actual()),JSON.stringify(["001 / L / 0 candidates", "002 / M / 3 candidates", "003 / L / 3 candidates"]),"domain readings in server order");
 expect.equal(await text("#measure"),"3","intake-ticket statistic");
 await page.getByRole("button",{name:"001 / L / 0 candidates",exact:true}).click();
 expect.equal(await text("#detail"),"ABC A:B:> A:B:<","selected raw data, not a recalculation");
 await page.locator("#label").fill("L");await page.locator("#source").fill("ABC A:B:> A:B:<");
 await Promise.all([
  page.waitForResponse(r=>new URL(r.url()).pathname==="/desk/weighing-hypotheses/stamp-copy"&&r.status()===200),
  page.locator("#command").click()
 ]);await wait();
 expect.equal(await text("#version"),"4","command revision");
 expect.equal(await text("#note"),"","command feedback");
 expect.equal(JSON.stringify(await actual()),JSON.stringify(["001 / L / 0 candidates", "002 / M / 3 candidates", "003 / L / 3 candidates", "004 / L / 3 candidates"]),"command rows");
 await page.reload();await wait();
 expect.equal(await text("#version"),"4","state persists on reload");
 expect.equal(await text("#count"),"4","server count after reload");
 expect.equal(await text("#note"),"","ephemeral command feedback cleared");

 const inspections=[{"source": "ABC A:B:> B:C:=", "v": 1, "expect": "Consistent only"}, {"source": "ABCD A:B:=", "v": 2, "expect": "2 possible"}];
 for(const [index,entry] of inspections.entries()){
   await submit("inspection-"+index,entry.source);
   expect.equal(await text("#annotation"),entry.expect,"domain projection of selected ticket");
 }
 const last=inspections.at(-1), previous=inspections[0];
 await page.locator("#inspect-previous").click();expect.equal(await text("#annotation"),previous.expect,"previous intake ticket");await page.locator("#inspect-next").click();expect.equal(await text("#annotation"),last.expect,"returned to latest ticket");expect.ok(await page.locator("#inspect-next").isDisabled(),"end clamps navigation");

 expect.ok(await page.locator("#source").isVisible() && await page.locator("#measure").isVisible(),"responsive journal controls");
}
