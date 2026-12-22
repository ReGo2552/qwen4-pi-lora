export async function run(page,{expect,viewport}){
 const wait=async()=>{
  await page.waitForFunction(()=>document.querySelector("#message")?.textContent==="Ready"&&!document.querySelector("#editor").hasAttribute("aria-busy"));
 };
 const submit=async(label,raw)=>{
  await page.locator("#label").fill(label);
  await page.locator("#source").fill(raw);
  await Promise.all([
   page.waitForResponse(r=>new URL(r.url()).pathname==="/desk/sunspot-index/capture"&&r.status()===200),
   page.locator("button[type=submit]").click()
  ]);await wait();
 };
 const actual=async()=>await page.locator("#observations li button").allTextContents();
 const text=(s)=>page.locator(s).textContent();
 await wait();
 expect.equal(await text("#count"),"0","new journal");
 await submit("L","K:0/K:1/K:0");await submit("M","A:3 B:2/A:1");await submit("L","A:3 B:2/A:1");
 expect.equal(JSON.stringify(await actual()),JSON.stringify(["001 / L / 0 index", "002 / M / 23 index", "003 / L / 23 index"]),"domain readings in server order");
 expect.equal(await text("#measure"),"23","intake-ticket statistic");
 await page.getByRole("button",{name:"001 / L / 0 index",exact:true}).click();
 expect.equal(await text("#detail"),"K:0/K:1/K:0","selected raw data, not a recalculation");
 await page.locator("#label").fill("L");await page.locator("#source").fill("K:0/K:1/K:0");
 await Promise.all([
  page.waitForResponse(r=>new URL(r.url()).pathname==="/desk/sunspot-index/paired-offset"&&r.status()===200),
  page.locator("#command").click()
 ]);await wait();
 expect.equal(await text("#version"),"3","command revision");
 expect.equal(await text("#note"),"23","command feedback");
 expect.equal(JSON.stringify(await actual()),JSON.stringify(["001 / L / 0 index", "002 / M / 23 index", "003 / L / 23 index"]),"command rows");
 await page.reload();await wait();
 expect.equal(await text("#version"),"3","state persists on reload");
 expect.equal(await text("#count"),"3","server count after reload");
 expect.equal(await text("#note"),"","ephemeral command feedback cleared");

 const inspections=[{"source": "K:0/K:1/K:0", "v": 0, "expect": "0 groups / 0 spots"}, {"source": "A:3 B:2/A:1", "v": 23, "expect": "2 groups / 3 spots"}];
 for(const [index,entry] of inspections.entries()){
   await submit("inspection-"+index,entry.source);
   expect.equal(await text("#annotation"),entry.expect,"domain projection of selected ticket");
 }
 const last=inspections.at(-1), previous=inspections[0];
 await page.locator("#toggle-source").click();expect.equal(await text("#annotation"),last.source,"literal source view");await page.locator("#toggle-source").click();expect.equal(await text("#annotation"),last.expect,"domain mode restored");

 expect.ok(await page.locator("#source").isVisible() && await page.locator("#measure").isVisible(),"responsive journal controls");
}
