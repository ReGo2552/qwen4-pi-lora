export async function run(page, {expect}) {
  const samples = [["[bad!] [x] [", "[bad!] [1] ["], ["a[ed]b[fn][ed]", "a[1]b[2][1]"]];
  const field = page.locator("#margin-index-source");
  const button = page.locator('#work button[type="submit"]');
  const view = page.locator("#margin-index-result");
  for (const [source, expected] of samples) {
    await field.fill(source);
    const requested = page.waitForRequest(r => new URL(r.url()).pathname === "/api/margin-index" && r.method() === "GET");
    await button.click();
    await requested;
    await page.waitForFunction(([id,want]) => document.getElementById(id)?.textContent === want, ["margin-index-result",expected]);
    expect.equal(await view.textContent(),expected,"response for " + JSON.stringify(source));
  }
  await page.locator("#line-mode").check();
  expect.equal(JSON.stringify(await page.locator("#line-view li").allTextContents()),JSON.stringify(samples[1][1].split("\n")),"line inspection");
  await page.locator("#line-mode").uncheck(); expect.equal(await page.locator("#line-view li").count(),0,"hidden inspection list");
}
