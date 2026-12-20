export async function run(page, {expect}) {
  const samples = [["0 3 6 1", "3"], ["0 3 5 1", "never"]];
  const field = page.locator("#model-carts-source");
  const button = page.locator('#work button[type="submit"]');
  const view = page.locator("#model-carts-result");
  for (const [source, expected] of samples) {
    await field.fill(source);
    const requested = page.waitForRequest(r => new URL(r.url()).pathname === "/api/model-carts" && r.method() === "POST");
    await button.click();
    await requested;
    await page.waitForFunction(([id,want]) => document.getElementById(id)?.textContent === want, ["model-carts-result",expected]);
    expect.equal(await view.textContent(),expected,"response for " + JSON.stringify(source));
  }
  await page.locator("#line-mode").check();
  expect.equal(JSON.stringify(await page.locator("#line-view li").allTextContents()),JSON.stringify(samples[1][1].split("\n")),"line inspection");
  await page.locator("#line-mode").uncheck(); expect.equal(await page.locator("#line-view li").count(),0,"hidden inspection list");
}
