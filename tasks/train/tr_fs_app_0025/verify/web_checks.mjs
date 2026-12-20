export async function run(page, {expect}) {
  const samples = [["B#3", "60"], ["Cb4", "59"]];
  const field = page.locator("#piano-key-source");
  const button = page.locator('#work button[type="submit"]');
  const view = page.locator("#piano-key-result");
  for (const [source, expected] of samples) {
    await field.fill(source);
    const requested = page.waitForRequest(r => new URL(r.url()).pathname === "/api/piano-key" && r.method() === "POST");
    await button.click();
    await requested;
    await page.waitForFunction(([id,want]) => document.getElementById(id)?.textContent === want, ["piano-key-result",expected]);
    expect.equal(await view.textContent(),expected,"response for " + JSON.stringify(source));
  }
  await page.locator("#clip").click(); await page.locator("#clip").click();
  expect.equal(JSON.stringify(await page.locator("#pins li").allTextContents()),JSON.stringify([samples[1][1], samples[1][1]]),"append two pinned results");
}
