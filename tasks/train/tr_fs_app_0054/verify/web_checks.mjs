export async function run(page, {expect}) {
  const samples = [["0 11 6", "1 0 0 0 1 1"], ["0 4 8", "0 0 0 3 0 0"]];
  const field = page.locator("#chord-shape-source");
  const button = page.locator('#work button[type="submit"]');
  const view = page.locator("#chord-shape-result");
  for (const [source, expected] of samples) {
    await field.fill(source);
    const requested = page.waitForRequest(r => new URL(r.url()).pathname === "/api/chord-shape" && r.method() === "GET");
    await button.click();
    await requested;
    await page.waitForFunction(([id,want]) => document.getElementById(id)?.textContent === want, ["chord-shape-result",expected]);
    expect.equal(await view.textContent(),expected,"response for " + JSON.stringify(source));
  }
  expect.equal(await page.locator("#measure").textContent(),String(Array.from(samples[1][1]).length),"Unicode length");
}
