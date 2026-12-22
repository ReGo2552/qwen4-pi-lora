export async function run(page,{expect,viewport}){
 const wait=async()=>{
  await page.waitForFunction(()=>document.querySelector("#message")?.textContent==="Ready"&&!document.querySelector("#editor").hasAttribute("aria-busy"));
 };
 const submit=async(label,raw)=>{
  await page.locator("#label").fill(label);
  await page.locator("#source").fill(raw);
  await Promise.all([
   page.waitForResponse(r=>new URL(r.url()).pathname==="/desk/ripstop-ripples/capture"&&r.status()===200),
   page.locator("button[type=submit]").click()
  ]);await wait();
 };
 const actual=async()=>await page.locator("#observations li button").allTextContents();
 const text=(s)=>page.locator(s).textContent();
 await wait();
 expect.equal(await text("#count"),"0","new journal");
 await submit("L","3 4 1 1 2 3");await submit("M","2 2 0 0 2 2 -1 1");await submit("L","2 2 0 0 2 2 -1 1");
 expect.equal(JSON.stringify(await actual()),JSON.stringify(["001 / L / 5 crossings", "002 / M / 5 crossings"]),"domain readings in server order");
 expect.equal(await text("#measure"),"0","intake-ticket statistic");
 await page.getByRole("button",{name:"001 / L / 5 crossings",exact:true}).click();
 expect.equal(await text("#detail"),"2 2 0 0 2 2 -1 1","selected raw data, not a recalculation");
 await page.locator("#label").fill("L");await page.locator("#source").fill("3 4 1 1 2 3");
 await Promise.all([
  page.waitForResponse(r=>new URL(r.url()).pathname==="/desk/ripstop-ripples/personal-best"&&r.status()===200),
  page.locator("#command").click()
 ]);await wait();
 expect.equal(await text("#version"),"4","command revision");
 expect.equal(await text("#note"),"","command feedback");
 expect.equal(JSON.stringify(await actual()),JSON.stringify(["002 / M / 5 crossings"]),"command rows");
 await page.reload();await wait();
 expect.equal(await text("#version"),"4","state persists on reload");
 expect.equal(await text("#count"),"1","server count after reload");
 expect.equal(await text("#note"),"","ephemeral command feedback cleared");
 expect.ok(await page.locator("#source").isVisible() && await page.locator("#measure").isVisible(),"responsive journal controls");
}
