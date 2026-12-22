export async function run(page,{expect,viewport}){
 const wait=async()=>{
  await page.waitForFunction(()=>document.querySelector("#message")?.textContent==="Ready"&&!document.querySelector("#editor").hasAttribute("aria-busy"));
 };
 const submit=async(label,raw)=>{
  await page.locator("#label").fill(label);
  await page.locator("#source").fill(raw);
  await Promise.all([
   page.waitForResponse(r=>new URL(r.url()).pathname==="/desk/signature-cancel/capture"&&r.status()===200),
   page.locator("button[type=submit]").click()
  ]);await wait();
 };
 const actual=async()=>await page.locator("#observations li button").allTextContents();
 const text=(s)=>page.locator(s).textContent();
 await wait();
 expect.equal(await text("#count"),"0","new journal");
 await submit("L","0 3 5 4");await submit("M","2 2 -6 0");await submit("L","2 2 -6 0");
 expect.equal(JSON.stringify(await actual()),JSON.stringify(["001 / L / 1 naturals", "002 / M / 8 naturals", "003 / L / 8 naturals"]),"domain readings in server order");
 expect.equal(await text("#measure"),"3","intake-ticket statistic");
 await page.getByRole("button",{name:"001 / L / 1 naturals",exact:true}).click();
 expect.equal(await text("#detail"),"0 3 5 4","selected raw data, not a recalculation");
 await page.locator("#label").fill("L");await page.locator("#source").fill("0 3 5 4");
 await Promise.all([
  page.waitForResponse(r=>new URL(r.url()).pathname==="/desk/signature-cancel/paired-offset"&&r.status()===200),
  page.locator("#command").click()
 ]);await wait();
 expect.equal(await text("#version"),"3","command revision");
 expect.equal(await text("#note"),"7","command feedback");
 expect.equal(JSON.stringify(await actual()),JSON.stringify(["001 / L / 1 naturals", "002 / M / 8 naturals", "003 / L / 8 naturals"]),"command rows");
 await page.reload();await wait();
 expect.equal(await text("#version"),"3","state persists on reload");
 expect.equal(await text("#count"),"3","server count after reload");
 expect.equal(await text("#note"),"","ephemeral command feedback cleared");
 expect.ok(await page.locator("#source").isVisible() && await page.locator("#measure").isVisible(),"responsive journal controls");
}
