export async function run(page,{expect,viewport}){
 const wait=async()=>{
  await page.waitForFunction(()=>document.querySelector("#message")?.textContent==="Ready"&&!document.querySelector("#editor").hasAttribute("aria-busy"));
 };
 const submit=async(label,raw)=>{
  await page.locator("#label").fill(label);
  await page.locator("#source").fill(raw);
  await Promise.all([
   page.waitForResponse(r=>new URL(r.url()).pathname==="/desk/echo-tap/capture"&&r.status()===200),
   page.locator("button[type=submit]").click()
  ]);await wait();
 };
 const actual=async()=>await page.locator("#observations li button").allTextContents();
 const text=(s)=>page.locator(s).textContent();
 await wait();
 expect.equal(await text("#count"),"0","new journal");
 await submit("L","1 0 0");await submit("M","1 8 8 8");await submit("L","1 8 8 8");
 expect.equal(JSON.stringify(await actual()),JSON.stringify(["001 / L / 0 peak", "002 / M / 14 peak", "003 / L / 14 peak"]),"domain readings in server order");
 expect.equal(await text("#measure"),"14","intake-ticket statistic");
 await page.getByRole("button",{name:"001 / L / 0 peak",exact:true}).click();
 expect.equal(await text("#detail"),"1 0 0","selected raw data, not a recalculation");
 await page.locator("#label").fill("L");await page.locator("#source").fill("1 0 0");
 await Promise.all([
  page.waitForResponse(r=>new URL(r.url()).pathname==="/desk/echo-tap/inverted-table"&&r.status()===200),
  page.locator("#command").click()
 ]);await wait();
 expect.equal(await text("#version"),"3","command revision");
 expect.equal(await text("#note"),"","command feedback");
 expect.equal(JSON.stringify(await actual()),JSON.stringify(["002 / M / 14 peak", "003 / L / 14 peak", "001 / L / 0 peak"]),"command rows");
 await page.reload();await wait();
 expect.equal(await text("#version"),"3","state persists on reload");
 expect.equal(await text("#count"),"3","server count after reload");
 expect.equal(await text("#note"),"","ephemeral command feedback cleared");
 expect.ok(await page.locator("#source").isVisible() && await page.locator("#measure").isVisible(),"responsive journal controls");
}
