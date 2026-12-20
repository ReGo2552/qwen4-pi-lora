export async function run(page, {expect}) {
  const samples = [["3 -3 -4 -2 -1", "2:-7"], ["2 2 3 2 3", "1:5"]];
  const field = page.locator("#sunlit-bench-source");
  const button = page.locator('#work button[type="submit"]');
  const view = page.locator("#sunlit-bench-result");
  for (const [source, expected] of samples) {
    await field.fill(source);
    const requested = page.waitForRequest(r => new URL(r.url()).pathname === "/api/sunlit-bench" && r.method() === "GET");
    await button.click();
    await requested;
    await page.waitForFunction(([id,want]) => document.getElementById(id)?.textContent === want, ["sunlit-bench-result",expected]);
    expect.equal(await view.textContent(),expected,"response for " + JSON.stringify(source));
  }
  await page.locator("#clip").click(); await page.locator("#clip").click();
  expect.equal(JSON.stringify(await page.locator("#pins li").allTextContents()),JSON.stringify([samples[1][1], samples[1][1]]),"append two pinned results");
}
