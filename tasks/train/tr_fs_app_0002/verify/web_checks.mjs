export async function run(page, {expect}) {
  const samples = [["1:2 2:3", "open"], ["1:2 3:2 3:1", "closed"]];
  const field = page.locator("#tile-necklace-source");
  const button = page.locator('#work button[type="submit"]');
  const view = page.locator("#tile-necklace-result");
  for (const [source, expected] of samples) {
    await field.fill(source);
    const requested = page.waitForRequest(r => new URL(r.url()).pathname === "/api/tile-necklace" && r.method() === "GET");
    await button.click();
    await requested;
    await page.waitForFunction(([id,want]) => document.getElementById(id)?.textContent === want, ["tile-necklace-result",expected]);
    expect.equal(await view.textContent(),expected,"response for " + JSON.stringify(source));
  }
}
