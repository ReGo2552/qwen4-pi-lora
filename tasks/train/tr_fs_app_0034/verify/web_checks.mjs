export async function run(page, {expect}) {
  const samples = [["ё([)]", "mismatch@4"], ["α[()]", "depth:2"]];
  const field = page.locator("#stage-curtains-source");
  const button = page.locator('#work button[type="submit"]');
  const view = page.locator("#stage-curtains-result");
  for (const [source, expected] of samples) {
    await field.fill(source);
    const requested = page.waitForRequest(r => new URL(r.url()).pathname === "/api/stage-curtains" && r.method() === "GET");
    await button.click();
    await requested;
    await page.waitForFunction(([id,want]) => document.getElementById(id)?.textContent === want, ["stage-curtains-result",expected]);
    expect.equal(await view.textContent(),expected,"response for " + JSON.stringify(source));
  }
  await page.locator("#line-mode").check();
  expect.equal(JSON.stringify(await page.locator("#line-view li").allTextContents()),JSON.stringify(samples[1][1].split("\n")),"line inspection");
  await page.locator("#line-mode").uncheck(); expect.equal(await page.locator("#line-view li").count(),0,"hidden inspection list");
}
