export async function run(page, {expect}) {
  const samples = [["аабв", "абв"], ["abca", "abc"]];
  const field = page.locator("#fourth-page-source");
  const button = page.locator('#work button[type="submit"]');
  const view = page.locator("#fourth-page-result");
  for (const [source, expected] of samples) {
    await field.fill(source);
    const requested = page.waitForRequest(r => new URL(r.url()).pathname === "/api/fourth-page" && r.method() === "GET");
    await button.click();
    await requested;
    await page.waitForFunction(([id,want]) => document.getElementById(id)?.textContent === want, ["fourth-page-result",expected]);
    expect.equal(await view.textContent(),expected,"response for " + JSON.stringify(source));
  }
  await page.locator("#clip").click(); await page.locator("#clip").click();
  expect.equal(JSON.stringify(await page.locator("#pins li").allTextContents()),JSON.stringify([samples[1][1], samples[1][1]]),"append two pinned results");
}
