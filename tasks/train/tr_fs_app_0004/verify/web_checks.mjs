export async function run(page,{expect}) {
  await page.waitForFunction(()=>document.querySelectorAll("#screen li").length===3);
  await page.locator("#filter").selectOption("matte");
  expect.equal(await page.locator("#screen li").allTextContents().then(x=>x.join(",")),"M1","screen filter");
  expect.equal(await page.locator("#paper").isVisible(),false,"print sheets hidden on screen");
  await page.evaluate(()=>window.dispatchEvent(new Event("beforeprint")));
  expect.ok(await page.locator("#paper").isVisible() && !await page.locator("#tools").isVisible() && !await page.locator("#screen").isVisible(),"event enters proof mode");
  expect.equal((await page.locator("#paper li").allTextContents()).join(","),"G3,M1,G1","production order is not filtered");
  await page.evaluate(()=>window.dispatchEvent(new Event("afterprint")));
  expect.ok(await page.locator("#screen").isVisible() && !await page.locator("#paper").isVisible(),"restored screen");
  expect.equal(await page.locator("#filter").inputValue(),"matte","filter survived printing");
  await page.locator("#edition").selectOption("B");
  await page.waitForFunction(()=>document.querySelector("#screen li")?.textContent==="M4");
  await page.emulateMedia({media:"print"});
  expect.ok(await page.locator("#paper").isVisible() && !await page.locator("#screen").isVisible(),"native print CSS");
  expect.equal((await page.locator("#paper li").allTextContents()).join(","),"M4,G2","full second edition");
  await page.emulateMedia({media:"screen"});
}
