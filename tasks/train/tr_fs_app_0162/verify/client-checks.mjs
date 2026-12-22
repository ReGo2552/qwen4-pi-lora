export async function run(page,{expect,viewport}){
 const wait=async()=>{
  await page.waitForFunction(()=>document.querySelector("#message")?.textContent==="Ready"&&!document.querySelector("#editor").hasAttribute("aria-busy"));
 };
 const submit=async(label,raw)=>{
  await page.locator("#label").fill(label);
  await page.locator("#source").fill(raw);
  await Promise.all([
   page.waitForResponse(r=>new URL(r.url()).pathname==="/desk/go-cup/capture"&&r.status()===200),
   page.locator("button[type=submit]").click()
  ]);await wait();
 };
 const actual=async()=>await page.locator("#observations li button").allTextContents();
 const text=(s)=>page.locator(s).textContent();
 await wait();
 expect.equal(await text("#count"),"0","new journal");
 await submit("L","OO/OX");await submit("M",".../.X./...");await submit("L",".../.X./...");
 expect.equal(JSON.stringify(await actual()),JSON.stringify(["001 / L / 4 liberties", "002 / M / 4 liberties"]),"domain readings in server order");
 expect.equal(await text("#measure"),"0","intake-ticket statistic");
 await page.getByRole("button",{name:"001 / L / 4 liberties",exact:true}).click();
 expect.equal(await text("#detail"),".../.X./...","selected raw data, not a recalculation");
 await page.locator("#label").fill("L");await page.locator("#source").fill("OO/OX");
 await Promise.all([
  page.waitForResponse(r=>new URL(r.url()).pathname==="/desk/go-cup/personal-best"&&r.status()===200),
  page.locator("#command").click()
 ]);await wait();
 expect.equal(await text("#version"),"4","command revision");
 expect.equal(await text("#note"),"","command feedback");
 expect.equal(JSON.stringify(await actual()),JSON.stringify(["002 / M / 4 liberties"]),"command rows");
 await page.reload();await wait();
 expect.equal(await text("#version"),"4","state persists on reload");
 expect.equal(await text("#count"),"1","server count after reload");
 expect.equal(await text("#note"),"","ephemeral command feedback cleared");

 const inspections=[{"source": "OO/OX", "v": 0, "expect": "Captured"}, {"source": ".../.X./...", "v": 4, "expect": "4 liberties"}];
 for(const [index,entry] of inspections.entries()){
   await submit("inspection-"+index,entry.source);
   expect.equal(await text("#annotation"),entry.expect,"domain projection of selected ticket");
 }
 const last=inspections.at(-1), previous=inspections[0];
 await page.locator("#toggle-source").click();expect.equal(await text("#annotation"),last.source,"literal source view");await page.locator("#toggle-source").click();expect.equal(await text("#annotation"),last.expect,"domain mode restored");

 expect.ok(await page.locator("#source").isVisible() && await page.locator("#measure").isVisible(),"responsive journal controls");
}
