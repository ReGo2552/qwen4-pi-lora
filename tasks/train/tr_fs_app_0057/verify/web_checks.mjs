export async function run(page,{expect}) {
  const b=page.locator("#next");
  await page.waitForFunction(()=>document.querySelector("#leaf").textContent==="Cover");
  for (const [key,label] of [["plate+1","Plate"],["end/z","Colophon"]]){
    const req=page.waitForRequest(r=>new URL(r.url()).pathname==="/api/leaves");
    await b.click();expect.equal(new URL((await req).url()).searchParams.get("at"),key,"opaque token");
    await page.waitForFunction(x=>document.querySelector("#leaf").textContent===x,label);
  }
  expect.ok(await b.isDisabled(),"last leaf is terminal");
}
