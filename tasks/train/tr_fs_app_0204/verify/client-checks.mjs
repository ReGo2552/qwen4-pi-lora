export async function run(page,{expect,viewport}){
 const wait=async()=>{
  await page.waitForFunction(()=>document.querySelector("#message")?.textContent==="Ready"&&!document.querySelector("#editor").hasAttribute("aria-busy"));
 };
 const submit=async(label,raw)=>{
  await page.locator("#label").fill(label);
  await page.locator("#source").fill(raw);
  await Promise.all([
   page.waitForResponse(r=>new URL(r.url()).pathname==="/desk/accent-tour/capture"&&r.status()===200),
   page.locator("button[type=submit]").click()
  ]);await wait();
 };
 const actual=async()=>await page.locator("#observations li button").allTextContents();
 const text=(s)=>page.locator(s).textContent();
 await wait();
 expect.equal(await text("#count"),"0","new journal");
 await submit("L","^^");await submit("M","^a^^^e");await submit("L","^a^^^e");
 expect.equal(JSON.stringify(await actual()),JSON.stringify(["001 / L / 2 strokes", "002 / M / 6 strokes", "003 / L / 6 strokes"]),"domain readings in server order");
 expect.equal(await text("#measure"),"6","intake-ticket statistic");
 await page.getByRole("button",{name:"001 / L / 2 strokes",exact:true}).click();
 expect.equal(await text("#detail"),"^^","selected raw data, not a recalculation");
 await page.locator("#label").fill("L");await page.locator("#source").fill("^^");
 await Promise.all([
  page.waitForResponse(r=>new URL(r.url()).pathname==="/desk/accent-tour/inverted-table"&&r.status()===200),
  page.locator("#command").click()
 ]);await wait();
 expect.equal(await text("#version"),"3","command revision");
 expect.equal(await text("#note"),"","command feedback");
 expect.equal(JSON.stringify(await actual()),JSON.stringify(["002 / M / 6 strokes", "003 / L / 6 strokes", "001 / L / 2 strokes"]),"command rows");
 await page.reload();await wait();
 expect.equal(await text("#version"),"3","state persists on reload");
 expect.equal(await text("#count"),"3","server count after reload");
 expect.equal(await text("#note"),"","ephemeral command feedback cleared");

 const inspections=[{"source": "^a^^^e", "v": 6, "expect": "3 glyphs / 6 keys"}, {"source": "a ^e", "v": 4, "expect": "3 glyphs / 4 keys"}];
 for(const [index,entry] of inspections.entries()){
   await submit("inspection-"+index,entry.source);
   expect.equal(await text("#annotation"),entry.expect,"domain projection of selected ticket");
 }
 const last=inspections.at(-1), previous=inspections[0];
 await page.locator("#inspect-previous").click();expect.equal(await text("#annotation"),previous.expect,"previous intake ticket");await page.locator("#inspect-next").click();expect.equal(await text("#annotation"),last.expect,"returned to latest ticket");expect.ok(await page.locator("#inspect-next").isDisabled(),"end clamps navigation");

 expect.ok(await page.locator("#source").isVisible() && await page.locator("#measure").isVisible(),"responsive journal controls");
}
