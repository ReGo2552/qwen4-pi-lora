export async function run(page, {expect}) {
  const samples = [["0\n2 2 2\n2 2", "2"], ["1\n1 2 5\n2 3 6", "3"]];
  const field = page.locator("#duet-pulses-source");
  const button = page.locator('#work button[type="submit"]');
  const view = page.locator("#duet-pulses-result");
  for (const [source, expected] of samples) {
    await field.fill(source);
    const requested = page.waitForRequest(r => new URL(r.url()).pathname === "/api/duet-pulses" && r.method() === "POST");
    await button.click();
    await requested;
    await page.waitForFunction(([id,want]) => document.getElementById(id)?.textContent === want, ["duet-pulses-result",expected]);
    expect.equal(await view.textContent(),expected,"response for " + JSON.stringify(source));
  }
  await page.locator("#clip").click(); await page.locator("#clip").click();
  expect.equal(JSON.stringify(await page.locator("#pins li").allTextContents()),JSON.stringify([samples[1][1], samples[1][1]]),"append two pinned results");
}
