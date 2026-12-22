export async function run(page,{expect,viewport}){
 const wait=async()=>{
  await page.waitForFunction(()=>document.querySelector("#message")?.textContent==="Ready"&&!document.querySelector("#editor").hasAttribute("aria-busy"));
 };
 const submit=async(label,raw)=>{
  await page.locator("#label").fill(label);
  await page.locator("#source").fill(raw);
  await Promise.all([
   page.waitForResponse(r=>new URL(r.url()).pathname==="/desk/ink-trap/capture"&&r.status()===200),
   page.locator("button[type=submit]").click()
  ]);await wait();
 };
 const actual=async()=>await page.locator("#observations li button").allTextContents();
 const text=(s)=>page.locator(s).textContent();
 await wait();
 expect.equal(await text("#count"),"0","new journal");
 await submit("L",".../.#./...");await submit("M","#####/#.#.#/#####");await submit("L","#####/#.#.#/#####");
 expect.equal(JSON.stringify(await actual()),JSON.stringify(["001 / L / 0 pockets", "002 / M / 2 pockets", "003 / L / 2 pockets"]),"domain readings in server order");
 expect.equal(await text("#measure"),"2","intake-ticket statistic");
 await page.getByRole("button",{name:"001 / L / 0 pockets",exact:true}).click();
 expect.equal(await text("#detail"),".../.#./...","selected raw data, not a recalculation");
 await page.locator("#label").fill("L");await page.locator("#source").fill(".../.#./...");
 await Promise.all([
  page.waitForResponse(r=>new URL(r.url()).pathname==="/desk/ink-trap/seal"&&r.status()===200),
  page.locator("#command").click()
 ]);await wait();
 expect.equal(await text("#version"),"4","command revision");
 expect.equal(await text("#note"),"sealed","command feedback");
 expect.equal(JSON.stringify(await actual()),JSON.stringify(["001 / L / 0 pockets", "002 / M / 2 pockets", "003 / L / 2 pockets"]),"command rows");
 await page.reload();await wait();
 expect.equal(await text("#version"),"4","state persists on reload");
 expect.equal(await text("#count"),"3","server count after reload");
 expect.equal(await text("#note"),"","ephemeral command feedback cleared");
 expect.ok(await page.locator("#source").isVisible() && await page.locator("#measure").isVisible(),"responsive journal controls");
}
