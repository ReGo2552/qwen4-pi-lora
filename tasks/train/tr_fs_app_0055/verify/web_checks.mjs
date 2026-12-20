export async function run(page, {expect}) {
  const samples = [["1 3", ".#\n.#\n##"], ["0 2 1", ".#.\n.##"]];
  const field = page.locator("#step-canvas-source");
  const button = page.locator('#work button[type="submit"]');
  const view = page.locator("#step-canvas-result");
  for (const [source, expected] of samples) {
    await field.fill(source);
    const requested = page.waitForRequest(r => new URL(r.url()).pathname === "/api/step-canvas" && r.method() === "POST");
    await button.click();
    await requested;
    await page.waitForFunction(([id,want]) => document.getElementById(id)?.textContent === want, ["step-canvas-result",expected]);
    expect.equal(await view.textContent(),expected,"response for " + JSON.stringify(source));
  }
  await page.locator("#clip").click(); await page.locator("#clip").click();
  expect.equal(JSON.stringify(await page.locator("#pins li").allTextContents()),JSON.stringify([samples[1][1], samples[1][1]]),"append two pinned results");
}
