export async function run(page,{expect,viewport}){
 const wait=async()=>{
  await page.waitForFunction(()=>document.querySelector("#message")?.textContent==="Ready"&&!document.querySelector("#editor").hasAttribute("aria-busy"));
 };
 const submit=async(label,raw)=>{
  await page.locator("#label").fill(label);
  await page.locator("#source").fill(raw);
  await Promise.all([
   page.waitForResponse(r=>new URL(r.url()).pathname==="/desk/belt-pitch-error/capture"&&r.status()===200),
   page.locator("button[type=submit]").click()
  ]);await wait();
 };
 const actual=async()=>await page.locator("#observations li button").allTextContents();
 const text=(s)=>page.locator(s).textContent();
 await wait();
 expect.equal(await text("#count"),"0","new journal");
 await submit("L","20 0 5 10 15");await submit("M","20 0 6 9 15");await submit("L","20 0 6 9 15");
 expect.equal(JSON.stringify(await actual()),JSON.stringify(["001 / L / 0 scaled-width", "002 / M / 4 scaled-width", "003 / L / 4 scaled-width"]),"domain readings in server order");
 expect.equal(await text("#measure"),"0","intake-ticket statistic");
 await page.getByRole("button",{name:"001 / L / 0 scaled-width",exact:true}).click();
 expect.equal(await text("#detail"),"20 0 5 10 15","selected raw data, not a recalculation");
 await page.locator("#label").fill("L");await page.locator("#source").fill("20 0 5 10 15");
 await Promise.all([
  page.waitForResponse(r=>new URL(r.url()).pathname==="/desk/belt-pitch-error/local-rewind"&&r.status()===200),
  page.locator("#command").click()
 ]);await wait();
 expect.equal(await text("#version"),"4","command revision");
 expect.equal(await text("#note"),"","command feedback");
 expect.equal(JSON.stringify(await actual()),JSON.stringify(["001 / L / 0 scaled-width", "002 / M / 4 scaled-width"]),"command rows");
 await page.reload();await wait();
 expect.equal(await text("#version"),"4","state persists on reload");
 expect.equal(await text("#count"),"2","server count after reload");
 expect.equal(await text("#note"),"","ephemeral command feedback cleared");

 const inspections=[{"source": "10 1 4 9", "v": 3, "expect": "4..5"}, {"source": "20 0 5 10 15", "v": 0, "expect": "0..0"}];
 for(const [index,entry] of inspections.entries()){
   await submit("inspection-"+index,entry.source);
   expect.equal(await text("#annotation"),entry.expect,"domain projection of selected ticket");
 }
 const last=inspections.at(-1), previous=inspections[0];
 await page.locator("#inspect-previous").click();expect.equal(await text("#annotation"),previous.expect,"previous intake ticket");await page.locator("#inspect-next").click();expect.equal(await text("#annotation"),last.expect,"returned to latest ticket");expect.ok(await page.locator("#inspect-next").isDisabled(),"end clamps navigation");

 expect.ok(await page.locator("#source").isVisible() && await page.locator("#measure").isVisible(),"responsive journal controls");
}
