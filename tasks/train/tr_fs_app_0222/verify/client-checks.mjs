export async function run(page,{expect,viewport}){
 const wait=async()=>{
  await page.waitForFunction(()=>document.querySelector("#message")?.textContent==="Ready"&&!document.querySelector("#editor").hasAttribute("aria-busy"));
 };
 const submit=async(label,raw)=>{
  await page.locator("#label").fill(label);
  await page.locator("#source").fill(raw);
  await Promise.all([
   page.waitForResponse(r=>new URL(r.url()).pathname==="/desk/cube-carriage/capture"&&r.status()===200),
   page.locator("button[type=submit]").click()
  ]);await wait();
 };
 const actual=async()=>await page.locator("#observations li button").allTextContents();
 const text=(s)=>page.locator(s).textContent();
 await wait();
 expect.equal(await text("#count"),"0","new journal");
 await submit("L","0 10 10 1");await submit("M","300 300 300 9300");await submit("L","300 300 300 9300");
 expect.equal(JSON.stringify(await actual()),JSON.stringify(["001 / L / 0 kg", "002 / M / 10 kg", "003 / L / 10 kg"]),"domain readings in server order");
 expect.equal(await text("#measure"),"10","intake-ticket statistic");
 await page.getByRole("button",{name:"001 / L / 0 kg",exact:true}).click();
 expect.equal(await text("#detail"),"0 10 10 1","selected raw data, not a recalculation");
 await page.locator("#label").fill("L");await page.locator("#source").fill("0 10 10 1");
 await Promise.all([
  page.waitForResponse(r=>new URL(r.url()).pathname==="/desk/cube-carriage/tsv-summary"&&r.status()===200),
  page.locator("#command").click()
 ]);await wait();
 expect.equal(await text("#version"),"3","command revision");
 expect.equal(await text("#note"),"L\t0\nL\t10\nM\t10","command feedback");
 expect.equal(JSON.stringify(await actual()),JSON.stringify(["001 / L / 0 kg", "002 / M / 10 kg", "003 / L / 10 kg"]),"command rows");
 await page.reload();await wait();
 expect.equal(await text("#version"),"3","state persists on reload");
 expect.equal(await text("#count"),"3","server count after reload");
 expect.equal(await text("#note"),"","ephemeral command feedback cleared");

 const inspections=[{"source": "201 201 121 300", "v": 2, "expect": "1 kg volume premium"}, {"source": "300 300 300 9300", "v": 10, "expect": "0 kg volume premium"}];
 for(const [index,entry] of inspections.entries()){
   await submit("inspection-"+index,entry.source);
   expect.equal(await text("#annotation"),entry.expect,"domain projection of selected ticket");
 }
 const last=inspections.at(-1), previous=inspections[0];
 await page.locator("#toggle-source").click();expect.equal(await text("#annotation"),last.source,"literal source view");await page.locator("#toggle-source").click();expect.equal(await text("#annotation"),last.expect,"domain mode restored");

 expect.ok(await page.locator("#source").isVisible() && await page.locator("#measure").isVisible(),"responsive journal controls");
}
